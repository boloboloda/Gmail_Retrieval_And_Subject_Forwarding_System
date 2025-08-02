package worker

import (

	// "gmail-system/internal/apps/oauth"
	"gmail-system/internal/config"
	"gmail-system/internal/task"
	tt "gmail-system/internal/task/task"
	"time"

	"github.com/hibiken/asynq"
)

// StartWorker 启动任务处理服务器
func StartWorker() error {
	asynqServer := asynq.NewServer(
		task.RedisOpt,
		asynq.Config{
			Concurrency:     config.Config.Worker.Concurrency,
			ShutdownTimeout: 30 * time.Second, // 缩短关闭超时时间
			Queues: map[string]int{
				"critical": 10,
				"default":  5,
				"low":      1,
			},
			StrictPriority: true,
		},
	)

	// 注册任务处理器
	mux := asynq.NewServeMux()
	mux.Use(taskLoggingMiddleware)
	mux.HandleFunc(task.EmailProcessingTask, tt.HandleEmailProcessingForwardMailTask)
	// 启动服务器
	return asynqServer.Run(mux)
}
