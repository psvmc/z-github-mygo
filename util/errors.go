// Package util 提供错误处理、校验、格式化与控制台编码等通用工具。
package util

import (
	"errors"
	"fmt"
	"strings"
)

// BizError 统一封装业务错误，Message 为可直接展示给用户的中文提示。
type BizError struct {
	Code    string
	Message string
	Err     error
}

func (e *BizError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s（%s）：%v", e.Message, e.Code, e.Err)
	}
	return fmt.Sprintf("%s（%s）", e.Message, e.Code)
}

func (e *BizError) Unwrap() error { return e.Err }

// NewError 创建带中文提示的业务错误。
func NewError(code, message string, err error) *BizError {
	return &BizError{Code: code, Message: message, Err: err}
}

// WrapError 将底层错误包装为统一的中文业务错误。
func WrapError(err error, message string) *BizError {
	return &BizError{Code: "INTERNAL", Message: message, Err: err}
}

// Message 提取可展示给用户的中文错误文案。
func Message(err error) string {
	if err == nil {
		return ""
	}
	var biz *BizError
	if errors.As(err, &biz) {
		return biz.Message
	}
	msg := strings.TrimSpace(err.Error())
	if msg == "" {
		return "发生未知错误，请稍后重试"
	}
	return "操作失败：" + msg
}
