package gmail

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"google.golang.org/api/googleapi"
)

func init() {
	// 初始化随机数种子
	rand.Seed(time.Now().UnixNano())
}

// RetryConfig 重试配置
type RetryConfig struct {
	MaxAttempts  int           // 最大重试次数
	InitialDelay time.Duration // 初始延迟时间
	MaxDelay     time.Duration // 最大延迟时间
	Multiplier   float64       // 延迟倍数
	Jitter       bool          // 是否添加随机抖动
}

// DefaultRetryConfig 默认重试配置
func DefaultRetryConfig() *RetryConfig {
	return &RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 1 * time.Second,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
	}
}

// RetryableFunc 可重试的函数类型
type RetryableFunc func() error

// WithRetry 执行带重试的操作
func WithRetry(ctx context.Context, config *RetryConfig, fn RetryableFunc) error {
	if config == nil {
		config = DefaultRetryConfig()
	}

	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		// 执行函数
		err := fn()
		if err == nil {
			// 成功，无需重试
			if attempt > 1 {
				log.Printf("操作在第 %d 次尝试后成功", attempt)
			}
			return nil
		}

		lastErr = err

		// 检查是否可重试
		if !isRetryableError(err) {
			log.Printf("遇到不可重试的错误: %v", err)
			return err
		}

		// 如果不是最后一次尝试，则等待后重试
		if attempt < config.MaxAttempts {
			// 检查上下文是否已取消
			select {
			case <-ctx.Done():
				return fmt.Errorf("操作被取消: %w", ctx.Err())
			default:
			}

			log.Printf("第 %d 次尝试失败 (错误: %v)，%v 后重试", attempt, err, delay)

			// 等待延迟时间
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return fmt.Errorf("操作被取消: %w", ctx.Err())
			case <-timer.C:
				// 继续下一次尝试
			}

			// 计算下次延迟时间
			delay = calculateNextDelay(delay, config)
		}
	}

	return fmt.Errorf("操作在 %d 次尝试后仍然失败，最后错误: %w", config.MaxAttempts, lastErr)
}

// calculateNextDelay 计算下次延迟时间
func calculateNextDelay(currentDelay time.Duration, config *RetryConfig) time.Duration {
	nextDelay := time.Duration(float64(currentDelay) * config.Multiplier)
	
	// 限制最大延迟时间
	if nextDelay > config.MaxDelay {
		nextDelay = config.MaxDelay
	}

	// 添加随机抖动避免惊群效应
	if config.Jitter {
		jitterRange := float64(nextDelay) * 0.1 // 10%的抖动
		jitter := time.Duration(rand.Float64() * jitterRange)
		if rand.Float64() > 0.5 {
			nextDelay += jitter
		} else {
			nextDelay -= jitter
		}
		
		// 确保延迟时间不为负数
		if nextDelay < 0 {
			nextDelay = config.InitialDelay
		}
	}

	return nextDelay
}

// WithRetryAndBackoff 带指数退避的重试
func WithRetryAndBackoff(ctx context.Context, fn RetryableFunc) error {
	config := &RetryConfig{
		MaxAttempts:  5,
		InitialDelay: 500 * time.Millisecond,
		MaxDelay:     16 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
	}
	return WithRetry(ctx, config, fn)
}

// WithQuickRetry 快速重试（用于轻量级操作）
func WithQuickRetry(ctx context.Context, fn RetryableFunc) error {
	config := &RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     1 * time.Second,
		Multiplier:   2.0,
		Jitter:       false,
	}
	return WithRetry(ctx, config, fn)
}

// WithAuthRetry 认证相关操作的重试（包含令牌刷新）
func WithAuthRetry(ctx context.Context, refreshTokenFn func() error, fn RetryableFunc) error {
	var lastErr error
	maxAttempts := 2 // 认证错误最多重试2次

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// 如果是认证错误且不是最后一次尝试，则尝试刷新令牌
		if isAuthError(err) && attempt < maxAttempts {
			log.Printf("遇到认证错误，尝试刷新令牌: %v", err)
			
			if refreshErr := refreshTokenFn(); refreshErr != nil {
				log.Printf("刷新令牌失败: %v", refreshErr)
				return fmt.Errorf("认证失败且无法刷新令牌: %w", err)
			}
			
			log.Println("令牌刷新成功，重试操作")
			continue
		}

		// 非认证错误或已是最后一次尝试
		break
	}

	return lastErr
}

// isRetryableError 判断错误是否可重试
func isRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为Google API错误
	if googleErr, ok := err.(*googleapi.Error); ok {
		switch googleErr.Code {
		case http.StatusInternalServerError,    // 500
			http.StatusBadGateway,            // 502
			http.StatusServiceUnavailable,    // 503
			http.StatusGatewayTimeout,        // 504
			http.StatusTooManyRequests:       // 429
			return true
		}
	}

	return false
}

// isAuthError 判断是否为认证相关错误
func isAuthError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为Google API错误
	if googleErr, ok := err.(*googleapi.Error); ok {
		return googleErr.Code == http.StatusUnauthorized || googleErr.Code == http.StatusForbidden
	}

	return false
}