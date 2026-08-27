package httpapi

import (
	"net/http"
	"strconv"

	"example.com/tea-fermentation-control-service/domain"
)

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)

type pageParams struct {
	Limit  int
	Offset int
}

// parsePagination 读取并严格校验 limit/offset。
// 缺省使用默认值；非法整数、负数或超过上限的 limit 返回 400。
func parsePagination(r *http.Request) (pageParams, error) {
	p := pageParams{Limit: defaultPageLimit}
	if v := queryParam(r, "limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return p, domain.NewError(domain.ErrCodeValidation, "limit 必须是正整数")
		}
		if n > maxPageLimit {
			return p, domain.NewErrorf(domain.ErrCodeValidation, "limit 不能超过 %d", maxPageLimit)
		}
		p.Limit = n
	}
	if v := queryParam(r, "offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return p, domain.NewError(domain.ErrCodeValidation, "offset 必须是非负整数")
		}
		p.Offset = n
	}
	return p, nil
}

// slicePage 对已排序的全量列表做内存分页，返回当前页与 total。
func slicePage[T any](all []T, p pageParams) ([]T, int) {
	total := len(all)
	if p.Offset >= total {
		return []T{}, total
	}
	end := p.Offset + p.Limit
	if end > total {
		end = total
	}
	return all[p.Offset:end], total
}

// writeList 写分页列表响应。为保持既有前端/测试对 data 数组的解析方式不变，
// total 通过响应头返回；data 始终是 JSON 数组。
func writeList(w http.ResponseWriter, r *http.Request, data any, total int, p pageParams) {
	w.Header().Set("X-Total-Count", strconv.Itoa(total))
	w.Header().Set("X-Limit", strconv.Itoa(p.Limit))
	w.Header().Set("X-Offset", strconv.Itoa(p.Offset))
	writeOK(w, r, data)
}
