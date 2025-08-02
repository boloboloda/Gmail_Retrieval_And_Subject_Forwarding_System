package gmail

import (
	"errors"
	"fmt"
	"net/http"

	"google.golang.org/api/googleapi"
)

// Gmail API相关错误定义
var (
	// ErrCredentialsNotFound 凭证文件未找到
	ErrCredentialsNotFound = errors.New("gmail credentials file not found")
	
	// ErrTokenNotFound 令牌文件未找到
	ErrTokenNotFound = errors.New("gmail token file not found")
	
	// ErrTokenExpired 令牌已过期
	ErrTokenExpired = errors.New("gmail token expired")
	
	// ErrInvalidToken 无效令牌
	ErrInvalidToken = errors.New("invalid gmail token")
	
	// ErrAuthorizationFailed 授权失败
	ErrAuthorizationFailed = errors.New("gmail authorization failed")
	
	// ErrAPIQuotaExceeded API配额超限
	ErrAPIQuotaExceeded = errors.New("gmail API quota exceeded")
	
	// ErrMessageNotFound 邮件未找到
	ErrMessageNotFound = errors.New("gmail message not found")
	
	// ErrPermissionDenied 权限被拒绝
	ErrPermissionDenied = errors.New("gmail permission denied")
	
	// ErrRateLimitExceeded 速率限制超限
	ErrRateLimitExceeded = errors.New("gmail rate limit exceeded")
	
	// ErrServiceUnavailable 服务不可用
	ErrServiceUnavailable = errors.New("gmail service unavailable")
)

// GmailError Gmail错误结构
type GmailError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"reason,omitempty"`
	Err     error  `json:"-"`
}

// Error 实现error接口
func (e *GmailError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("Gmail API错误 [%d]: %s - %s (原因: %s)", e.Code, e.Message, e.Err.Error(), e.Reason)
	}
	return fmt.Sprintf("Gmail API错误 [%d]: %s (原因: %s)", e.Code, e.Message, e.Reason)
}

// Unwrap 返回原始错误
func (e *GmailError) Unwrap() error {
	return e.Err
}

// IsTemporary 判断是否为临时错误（可重试）
func (e *GmailError) IsTemporary() bool {
	switch e.Code {
	case http.StatusInternalServerError,    // 500
		http.StatusBadGateway,            // 502
		http.StatusServiceUnavailable,    // 503
		http.StatusGatewayTimeout,        // 504
		http.StatusTooManyRequests:       // 429
		return true
	}
	return false
}

// IsAuthError 判断是否为认证错误
func (e *GmailError) IsAuthError() bool {
	return e.Code == http.StatusUnauthorized || e.Code == http.StatusForbidden
}

// IsQuotaError 判断是否为配额错误
func (e *GmailError) IsQuotaError() bool {
	return e.Code == http.StatusTooManyRequests || e.Reason == "quotaExceeded" || e.Reason == "rateLimitExceeded"
}

// NewGmailError 创建Gmail错误
func NewGmailError(code int, message, reason string, err error) *GmailError {
	return &GmailError{
		Code:    code,
		Message: message,
		Reason:  reason,
		Err:     err,
	}
}

// HandleGoogleAPIError 处理Google API错误
func HandleGoogleAPIError(err error) error {
	if err == nil {
		return nil
	}

	// 检查是否为Google API错误
	if googleErr, ok := err.(*googleapi.Error); ok {
		gmailErr := &GmailError{
			Code:    googleErr.Code,
			Message: googleErr.Message,
			Err:     err,
		}

		// 根据错误码设置具体的错误信息
		switch googleErr.Code {
		case http.StatusUnauthorized:
			gmailErr.Message = "认证失败，请检查授权令牌"
			gmailErr.Reason = "unauthorized"
		case http.StatusForbidden:
			gmailErr.Message = "权限不足，请检查API权限配置"
			gmailErr.Reason = "forbidden"
		case http.StatusNotFound:
			gmailErr.Message = "请求的资源未找到"
			gmailErr.Reason = "notFound"
		case http.StatusTooManyRequests:
			gmailErr.Message = "请求频率过高，请稍后重试"
			gmailErr.Reason = "rateLimitExceeded"
		case http.StatusInternalServerError:
			gmailErr.Message = "Gmail服务内部错误"
			gmailErr.Reason = "internalError"
		case http.StatusServiceUnavailable:
			gmailErr.Message = "Gmail服务暂时不可用"
			gmailErr.Reason = "serviceUnavailable"
		}

		// 检查错误详情
		if len(googleErr.Errors) > 0 {
			firstError := googleErr.Errors[0]
			if firstError.Reason != "" {
				gmailErr.Reason = firstError.Reason
			}
		}

		return gmailErr
	}

	// 其他错误类型
	return err
}

// IsRetryableError 判断错误是否可重试
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为Gmail错误
	if gmailErr, ok := err.(*GmailError); ok {
		return gmailErr.IsTemporary()
	}

	// 检查是否为Google API错误
	if googleErr, ok := err.(*googleapi.Error); ok {
		switch googleErr.Code {
		case http.StatusInternalServerError,
			http.StatusBadGateway,
			http.StatusServiceUnavailable,
			http.StatusGatewayTimeout,
			http.StatusTooManyRequests:
			return true
		}
	}

	return false
}

// IsAuthError 判断是否为认证相关错误
func IsAuthError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为Gmail错误
	if gmailErr, ok := err.(*GmailError); ok {
		return gmailErr.IsAuthError()
	}

	// 检查是否为Google API错误
	if googleErr, ok := err.(*googleapi.Error); ok {
		return googleErr.Code == http.StatusUnauthorized || googleErr.Code == http.StatusForbidden
	}

	// 检查预定义错误
	switch err {
	case ErrTokenExpired, ErrInvalidToken, ErrAuthorizationFailed:
		return true
	}

	return false
}

// IsQuotaError 判断是否为配额相关错误
func IsQuotaError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为Gmail错误
	if gmailErr, ok := err.(*GmailError); ok {
		return gmailErr.IsQuotaError()
	}

	// 检查是否为Google API错误
	if googleErr, ok := err.(*googleapi.Error); ok {
		if googleErr.Code == http.StatusTooManyRequests {
			return true
		}
		// 检查错误详情
		for _, errDetail := range googleErr.Errors {
			if errDetail.Reason == "quotaExceeded" || errDetail.Reason == "rateLimitExceeded" {
				return true
			}
		}
	}

	// 检查预定义错误
	return err == ErrAPIQuotaExceeded || err == ErrRateLimitExceeded
}