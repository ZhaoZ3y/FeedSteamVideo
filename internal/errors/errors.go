// Package errors 定义应用层错误码和错误处理
package errors

import "fmt"

// ErrorCode 错误代码类型
type ErrorCode int

const (
	// 通用错误码
	CodeOK              ErrorCode = 0
	CodeInternalError   ErrorCode = 1
	CodeBadRequest      ErrorCode = 400
	CodeUnauthorized    ErrorCode = 401
	CodeForbidden       ErrorCode = 403
	CodeNotFound        ErrorCode = 404
	CodeConflict        ErrorCode = 409
	CodeTooManyRequests ErrorCode = 429

	// 业务错误码
	CodeUserNotFound      ErrorCode = 1001
	CodeInvalidPassword   ErrorCode = 1002
	CodeUserAlreadyExists ErrorCode = 1003
	CodeInvalidToken      ErrorCode = 1004
	CodeTokenExpired      ErrorCode = 1005

	CodeVideoNotFound     ErrorCode = 2001
	CodeInvalidVideoFile  ErrorCode = 2002
	CodeVideoAlreadyExists ErrorCode = 2003

	CodeCommentNotFound   ErrorCode = 3001
	CodeInvalidComment    ErrorCode = 3002

	CodeInteractionError  ErrorCode = 4001

	CodeSearchError       ErrorCode = 5001
)

// APIError API 错误响应
type APIError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Error 实现 error 接口
func (e *APIError) Error() string {
	return fmt.Sprintf("code=%d, message=%s", e.Code, e.Message)
}

// NewError 创建新的 API 错误
func NewError(code ErrorCode, message string) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
	}
}

// NewErrorWithDetails 创建带详情的 API 错误
func NewErrorWithDetails(code ErrorCode, message string, details interface{}) *APIError {
	return &APIError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// 预定义的常见错误

// ErrInternalError 内部错误
func ErrInternalError(msg string) *APIError {
	if msg == "" {
		msg = "Internal server error"
	}
	return NewError(CodeInternalError, msg)
}

// ErrBadRequest 请求参数错误
func ErrBadRequest(msg string) *APIError {
	if msg == "" {
		msg = "Bad request"
	}
	return NewError(CodeBadRequest, msg)
}

// ErrUnauthorized 未授权
func ErrUnauthorized(msg string) *APIError {
	if msg == "" {
		msg = "Unauthorized"
	}
	return NewError(CodeUnauthorized, msg)
}

// ErrForbidden 禁止访问
func ErrForbidden(msg string) *APIError {
	if msg == "" {
		msg = "Forbidden"
	}
	return NewError(CodeForbidden, msg)
}

// ErrNotFound 资源不存在
func ErrNotFound(msg string) *APIError {
	if msg == "" {
		msg = "Not found"
	}
	return NewError(CodeNotFound, msg)
}

// ErrConflict 资源冲突
func ErrConflict(msg string) *APIError {
	if msg == "" {
		msg = "Conflict"
	}
	return NewError(CodeConflict, msg)
}

// ErrUserNotFound 用户不存在
func ErrUserNotFound() *APIError {
	return NewError(CodeUserNotFound, "User not found")
}

// ErrInvalidPassword 密码错误
func ErrInvalidPassword() *APIError {
	return NewError(CodeInvalidPassword, "Invalid password")
}

// ErrInvalidToken 无效的 Token
func ErrInvalidToken() *APIError {
	return NewError(CodeInvalidToken, "Invalid token")
}

// ErrTokenExpired Token 已过期
func ErrTokenExpired() *APIError {
	return NewError(CodeTokenExpired, "Token expired")
}

// ErrVideoNotFound 视频不存在
func ErrVideoNotFound() *APIError {
	return NewError(CodeVideoNotFound, "Video not found")
}

// ErrCommentNotFound 评论不存在
func ErrCommentNotFound() *APIError {
	return NewError(CodeCommentNotFound, "Comment not found")
}
