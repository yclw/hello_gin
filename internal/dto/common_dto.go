package dto

import "net/http"

const (
	StatusBadRequest          = http.StatusBadRequest          // 400 请求错误
	StatusUnauthorized        = http.StatusUnauthorized        // 401 未授权
	StatusForbidden           = http.StatusForbidden           // 403 禁止访问
	StatusNotFound            = http.StatusNotFound            // 404 未找到
	StatusConflict            = http.StatusConflict            // 409 冲突
	StatusInternalServerError = http.StatusInternalServerError // 500 内部服务器错误
)

// 统一响应格式
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// 成功响应
func Success(data interface{}) Response {
	return Response{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
	}
}

// 成功响应（自定义消息）
func SuccessWithMsg(message string, data interface{}) Response {
	return Response{
		Code:    http.StatusOK,
		Message: message,
		Data:    data,
	}
}

// 错误响应
func Error(code int, message string) Response {
	return Response{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}

// 常见错误响应

// 400 请求错误
func BadRequest(message string) Response {
	return Error(StatusBadRequest, message)
}

// 401 未授权
func Unauthorized(message string) Response {
	return Error(StatusUnauthorized, message)
}

// 403 禁止访问
func Forbidden(message string) Response {
	return Error(StatusForbidden, message)
}

// 404 未找到
func NotFound(message string) Response {
	return Error(StatusNotFound, message)
}

// 409 冲突
func Conflict(message string) Response {
	return Error(StatusConflict, message)
}

// 500 内部服务器错误
func InternalServerError(message string) Response {
	return Error(StatusInternalServerError, message)
}
