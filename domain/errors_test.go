package domain

import (
	"errors"
	"net/http"
	"testing"
)

func TestAppErrorStatus(t *testing.T) {
	cases := []struct {
		code   ErrorCode
		status int
	}{
		{ErrCodeNotFound, http.StatusNotFound},
		{ErrCodeConflict, http.StatusConflict},
		{ErrCodeValidation, http.StatusBadRequest},
		{ErrCodeInvalidState, http.StatusBadRequest},
		{ErrCodeBadRequest, http.StatusBadRequest},
		{ErrCodeInternal, http.StatusInternalServerError},
	}
	for _, c := range cases {
		err := NewError(c.code, "test")
		if err.Status != c.status {
			t.Errorf("%s 的 HTTP 状态应为 %d，得到 %d", c.code, c.status, err.Status)
		}
	}
}

func TestAsAppError(t *testing.T) {
	appErr := NewError(ErrCodeValidation, "参数错误")
	got := AsAppError(appErr)
	if got != appErr {
		t.Error("业务错误应原样返回")
	}
	plain := errors.New("boom")
	got = AsAppError(plain)
	if got.Code != ErrCodeInternal {
		t.Errorf("普通错误应包装为内部错误：%s", got.Code)
	}
	if AsAppError(nil) != nil {
		t.Error("nil 应返回 nil")
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(NewError(ErrCodeNotFound, "missing")) {
		t.Error("NOT_FOUND 应识别为不存在")
	}
	if IsNotFound(NewError(ErrCodeConflict, "conflict")) {
		t.Error("CONFLICT 不应识别为不存在")
	}
	if !IsNotFound(ErrNotFound) {
		t.Error("哨兵 ErrNotFound 应识别为不存在")
	}
}

func TestAppErrorWithDetail(t *testing.T) {
	err := NewError(ErrCodeBadRequest, "解析失败").WithDetail("json: cannot unmarshal")
	if err.Detail != "json: cannot unmarshal" {
		t.Errorf("Detail 设置失败：%s", err.Detail)
	}
	if err.Error() == "" {
		t.Error("Error() 不应为空")
	}
}
