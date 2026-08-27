// Package httpapi 实现 REST API 层：路由注册、请求解析、
// 统一响应格式与错误映射。所有接口均返回统一 JSON 结构。
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"example.com/tea-fermentation-control-service/domain"
	"example.com/tea-fermentation-control-service/middleware"
)

// maxBodyBytes 请求体大小上限（256KB）。
const maxBodyBytes = 256 << 10

// Response 统一成功响应格式。
type Response struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	RequestID string `json:"requestId,omitempty"`
}

// writeJSON 写 JSON 响应。
func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

// writeOK 写统一成功响应（HTTP 200）。
func writeOK(w http.ResponseWriter, r *http.Request, data any) {
	writeJSON(w, r, http.StatusOK, Response{
		Code:      0,
		Message:   "ok",
		Data:      data,
		RequestID: middleware.GetRequestID(r.Context()),
	})
}

// writeCreated 写统一成功响应（HTTP 201）。
func writeCreated(w http.ResponseWriter, r *http.Request, data any) {
	writeJSON(w, r, http.StatusCreated, Response{
		Code:      0,
		Message:   "created",
		Data:      data,
		RequestID: middleware.GetRequestID(r.Context()),
	})
}

// writeError 写统一错误响应。
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	middleware.WriteError(w, r, err)
}

// decodeJSON 解析 JSON 请求体，限制大小并拒绝多余字段。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return domain.NewError(domain.ErrCodeBadRequest, "请求体过大").WithDetail(err.Error())
		}
		return domain.NewError(domain.ErrCodeBadRequest, "请求体 JSON 解析失败").WithDetail(err.Error())
	}
	// 拒绝多个 JSON 对象
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return domain.NewError(domain.ErrCodeBadRequest, "请求体必须为单个 JSON 对象")
	}
	return nil
}

// pathID 从路径中提取 {id} 参数。
func pathID(r *http.Request) string {
	id := r.PathValue("id")
	return strings.TrimSpace(id)
}

// requirePathID 校验并返回路径参数 id；缺失时返回统一校验错误。
func requirePathID(r *http.Request) (string, error) {
	id := pathID(r)
	if id == "" {
		return "", domain.NewError(domain.ErrCodeValidation, "缺少路径参数 id")
	}
	return id, nil
}

// operator 从请求头 X-Operator 读取操作人。
func operator(r *http.Request) string {
	op := strings.TrimSpace(r.Header.Get("X-Operator"))
	if op == "" {
		return "anonymous"
	}
	return op
}

// queryParam 读取查询参数。
func queryParam(r *http.Request, key string) string {
	return strings.TrimSpace(r.URL.Query().Get(key))
}

// queryInt 读取整数查询参数。
func queryInt(r *http.Request, key string, def int) int {
	v := queryParam(r, key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
