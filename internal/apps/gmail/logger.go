package gmail

import (
	"context"
	"fmt"
	"log"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (	
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

// String 返回日志级别字符串
func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Logger Gmail客户端专用日志记录器
type Logger struct {
	level  LogLevel
	prefix string
}

// NewLogger 创建新的日志记录器
func NewLogger(level LogLevel) *Logger {
	return &Logger{
		level:  level,
		prefix: "[Gmail]",
	}
}

// logf 格式化日志输出
func (l *Logger) logf(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}
	
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	log.Printf("%s %s [%s] %s", timestamp, l.prefix, level.String(), message)
}

// Debug 调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	l.logf(DEBUG, format, args...)
}

// Info 信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	l.logf(INFO, format, args...)
}

// Warn 警告日志
func (l *Logger) Warn(format string, args ...interface{}) {
	l.logf(WARN, format, args...)
}

// Error 错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	l.logf(ERROR, format, args...)
}

// LogError 记录错误详情
func (l *Logger) LogError(operation string, err error) {
	if err == nil {
		return
	}

	// 检查是否为Gmail错误
	if gmailErr, ok := err.(*GmailError); ok {
		l.Error("操作失败: %s - 错误码: %d, 消息: %s, 原因: %s", 
			operation, gmailErr.Code, gmailErr.Message, gmailErr.Reason)
	} else {
		l.Error("操作失败: %s - 错误: %v", operation, err)
	}
}

// LogRetry 记录重试信息
func (l *Logger) LogRetry(operation string, attempt int, err error, delay time.Duration) {
	l.Warn("操作重试: %s - 第%d次尝试失败 (错误: %v), %v后重试", 
		operation, attempt, err, delay)
}

// LogSuccess 记录成功操作
func (l *Logger) LogSuccess(operation string, duration time.Duration) {
	l.Info("操作成功: %s - 耗时: %v", operation, duration)
}

// LogAuth 记录认证相关操作
func (l *Logger) LogAuth(operation string, success bool, err error) {
	if success {
		l.Info("认证操作成功: %s", operation)
	} else {
		l.Error("认证操作失败: %s - 错误: %v", operation, err)
	}
}

// LogAPICall 记录API调用
func (l *Logger) LogAPICall(method, endpoint string, duration time.Duration, err error) {
	if err != nil {
		l.Error("API调用失败: %s %s - 耗时: %v, 错误: %v", method, endpoint, duration, err)
	} else {
		l.Debug("API调用成功: %s %s - 耗时: %v", method, endpoint, duration)
	}
}

// 全局日志记录器实例
var globalLogger = NewLogger(INFO)

// SetLogLevel 设置全局日志级别
func SetLogLevel(level LogLevel) {
	globalLogger.level = level
}

// Debug 全局调试日志
func Debug(format string, args ...interface{}) {
	globalLogger.Debug(format, args...)
}

// Info 全局信息日志
func Info(format string, args ...interface{}) {
	globalLogger.Info(format, args...)
}

// Warn 全局警告日志
func Warn(format string, args ...interface{}) {
	globalLogger.Warn(format, args...)
}

// Error 全局错误日志
func Error(format string, args ...interface{}) {
	globalLogger.Error(format, args...)
}

// LogError 全局错误记录
func LogError(operation string, err error) {
	globalLogger.LogError(operation, err)
}

// LogSuccess 全局成功记录
func LogSuccess(operation string, duration time.Duration) {
	globalLogger.LogSuccess(operation, duration)
}

// LogAuth 全局认证记录
func LogAuth(operation string, success bool, err error) {
	globalLogger.LogAuth(operation, success, err)
}

// LogAPICall 全局API调用记录
func LogAPICall(method, endpoint string, duration time.Duration, err error) {
	globalLogger.LogAPICall(method, endpoint, duration, err)
}

// withTiming 包装函数以记录执行时间
func withTiming(operation string, fn func() error) error {
	start := time.Now()
	err := fn()
	duration := time.Since(start)
	
	if err != nil {
		LogError(operation, err)
	} else {
		LogSuccess(operation, duration)
	}
	
	return err
}

// WithTiming 执行函数并记录时间
func WithTiming(operation string, fn func() error) error {
	return withTiming(operation, fn)
}

// WithTimingContext 带上下文的计时执行
func WithTimingContext(ctx context.Context, operation string, fn func(context.Context) error) error {
	start := time.Now()
	err := fn(ctx)
	duration := time.Since(start)
	
	if err != nil {
		LogError(operation, err)
	} else {
		LogSuccess(operation, duration)
	}
	
	return err
}