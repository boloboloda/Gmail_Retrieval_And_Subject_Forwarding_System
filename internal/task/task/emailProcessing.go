package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gmail-system/internal/apps/gmail"
	"gmail-system/internal/db"
	"gmail-system/internal/interfaces"
	"gmail-system/internal/logger"
	"gmail-system/internal/models"
	"gmail-system/internal/repository"
	"gmail-system/internal/services"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

// TaskPayload 任务载荷结构
type TaskPayload struct {
	UserID    string `json:"user_id,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// EmailProcessor 邮件处理器
type EmailProcessor struct {
	gmailClient *gmail.GmailClient
	ruleEngine  interfaces.RuleEngine
	keywordRepo repository.KeywordRepository
	targetRepo  repository.TargetRepository
	logRepo     repository.LogRepository
	db          *gorm.DB
}

// NewEmailProcessor 创建新的邮件处理器
func NewEmailProcessor(ctx context.Context) (*EmailProcessor, error) {
	// 初始化Gmail客户端
	gmailClient, err := gmail.NewGmailClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("初始化Gmail客户端失败: %w", err)
	}

	// 初始化仓储层
	keywordRepo := repository.NewKeywordRepository(ctx)
	targetRepo := repository.NewTargetRepository(ctx)
	logRepo := repository.NewLogRepository(ctx)

	// 初始化规则引擎
	ruleEngine := services.NewRuleEngineService(keywordRepo, targetRepo)

	// 获取数据库连接
	database := db.DB(ctx)

	return &EmailProcessor{
		gmailClient: gmailClient,
		ruleEngine:  ruleEngine,
		keywordRepo: keywordRepo,
		targetRepo:  targetRepo,
		logRepo:     logRepo,
		db:          database,
	}, nil
}

// HandleEmailProcessingForwardMailTask 处理邮件转发任务的主要入口点
// 该方法实现了一个健壮的邮件处理流程，包括错误处理、事务管理和日志记录
func HandleEmailProcessingForwardMailTask(ctx context.Context, t *asynq.Task) error {
	// 1. 初始化任务处理器
	processor, err := NewEmailProcessor(ctx)
	if err != nil {
		return fmt.Errorf("初始化邮件处理器失败: %w", err)
	}
	defer processor.cleanup(ctx)

	// 2. 解析任务参数
	payload, err := processor.parseTaskPayload(t)
	if err != nil {
		logger.ErrorF(ctx, "解析任务参数失败: %v", err)
		return fmt.Errorf("解析任务参数失败: %w", err)
	}

	logger.InfoF(ctx, "开始执行邮件处理任务, user_id: %s, timestamp: %s",
		payload.UserID, time.Unix(payload.Timestamp, 0))

	// 3. 验证Gmail客户端认证状态
	if err := processor.validateAuthentication(ctx); err != nil {
		logger.ErrorF(ctx, "Gmail认证验证失败: %v", err)
		return fmt.Errorf("Gmail认证验证失败: %w", err)
	}

	// 4. 获取未读邮件列表
	unreadMessages, err := processor.getUnreadMessages(ctx)
	if err != nil {
		logger.ErrorF(ctx, "获取未读邮件失败: %v", err)
		return fmt.Errorf("获取未读邮件失败: %w", err)
	}

	if len(unreadMessages) == 0 {
		logger.InfoF(ctx, "未找到需要处理的未读邮件")
		return nil
	}

	logger.InfoF(ctx, "找到未读邮件, count: %d", len(unreadMessages))

	// 5. 遍历处理每封邮件
	var processedCount, failedCount int
	for _, message := range unreadMessages {
		// 检查上下文是否已取消
		select {
		case <-ctx.Done():
			logger.InfoF(ctx, "邮件处理任务被取消, processed: %d, failed: %d", processedCount, failedCount)
			return ctx.Err()
		default:
		}

		if err := processor.processSingleEmail(ctx, message); err != nil {
			logger.ErrorF(ctx, "处理单封邮件失败, message_id: %s, subject: %s, error: %v",
				message.ID, message.Subject, err)
			failedCount++
			continue
		}
		processedCount++
	}

	logger.InfoF(ctx, "邮件处理任务完成, total: %d, processed: %d, failed: %d",
		len(unreadMessages), processedCount, failedCount)

	return nil
}

// parseTaskPayload 解析任务载荷
func (p *EmailProcessor) parseTaskPayload(t *asynq.Task) (*TaskPayload, error) {
	var payload TaskPayload

	// 如果任务载荷为空，使用默认值
	if len(t.Payload()) == 0 {
		payload = TaskPayload{
			UserID:    "me", // Gmail API默认用户ID
			Timestamp: time.Now().Unix(),
		}
		return &payload, nil
	}

	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return nil, fmt.Errorf("解析JSON载荷失败: %w", err)
	}

	// 设置默认值
	if payload.UserID == "" {
		payload.UserID = "me"
	}
	if payload.Timestamp == 0 {
		payload.Timestamp = time.Now().Unix()
	}

	return &payload, nil
}

// validateAuthentication 验证Gmail认证状态
func (p *EmailProcessor) validateAuthentication(ctx context.Context) error {
	isValid, err := p.gmailClient.IsAuthValid()
	if err != nil {
		return fmt.Errorf("检查认证状态失败: %w", err)
	}

	if !isValid {
		// 尝试刷新认证令牌
		if refreshErr := p.gmailClient.RefreshAuth(ctx); refreshErr != nil {
			return fmt.Errorf("刷新认证令牌失败: %w", refreshErr)
		}
		logger.InfoF(ctx, "已刷新Gmail认证令牌")
	}

	return nil
}

// getUnreadMessages 获取未读邮件列表
func (p *EmailProcessor) getUnreadMessages(ctx context.Context) ([]*gmail.MessageInfo, error) {
	// 获取未读邮件，限制数量避免过载
	const maxMessages = 50
	messages, err := p.gmailClient.SearchUnreadMessages(ctx, maxMessages)
	if err != nil {
		return nil, fmt.Errorf("搜索未读邮件失败: %w", err)
	}

	return messages, nil
}

// processSingleEmail 处理单封邮件
// 这是核心的邮件处理逻辑，包含完整的错误处理和事务管理
func (p *EmailProcessor) processSingleEmail(ctx context.Context, message *gmail.MessageInfo) error {
	logger.InfoF(ctx, "开始处理邮件, message_id: %s, subject: %s, from: %s",
		message.ID, message.Subject, message.From)

	// 1. 解析邮件主题
	parsedSubject, err := p.parseEmailSubject(message.Subject)
	if err != nil {
		logger.WarnF(ctx, "邮件主题格式不符合规则，标记为已读后跳过, message_id: %s, subject: %s, error: %v",
			message.ID, message.Subject, err)

		// 标记为已读以避免重复处理
		if markErr := p.gmailClient.MarkAsRead(ctx, message.ID); markErr != nil {
			logger.ErrorF(ctx, "标记邮件为已读失败, message_id: %s, error: %v", message.ID, markErr)
		}
		return nil // 这不是错误，只是跳过处理
	}

	// 2. 验证关键词是否存在且有效
	if err := p.validateKeyword(ctx, parsedSubject.Keyword); err != nil {
		logger.WarnF(ctx, "关键词验证失败，标记为已读后跳过, message_id: %s, keyword: %s, error: %v",
			message.ID, parsedSubject.Keyword, err)

		if markErr := p.gmailClient.MarkAsRead(ctx, message.ID); markErr != nil {
			logger.ErrorF(ctx, "标记邮件为已读失败, message_id: %s, error: %v", message.ID, markErr)
		}
		return nil
	}

	// 3. 开始数据库事务
	tx := p.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("开始数据库事务失败: %w", tx.Error)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			logger.ErrorF(ctx, "事务执行过程中发生panic, panic: %v, message_id: %s", r, message.ID)
		}
	}()

	// 4. 在事务中获取转发目标
	target, err := p.getForwardTarget(ctx, tx, parsedSubject.TargetName)
	if err != nil {
		tx.Rollback()
		logger.ErrorF(ctx, "获取转发目标失败, target_name: %s, error: %v", parsedSubject.TargetName, err)

		// 记录失败日志
		p.logForwardingResult(ctx, message, parsedSubject.Keyword, parsedSubject.TargetName, "", false, err.Error())

		// 标记为已读
		if markErr := p.gmailClient.MarkAsRead(ctx, message.ID); markErr != nil {
			logger.ErrorF(ctx, "标记邮件为已读失败, message_id: %s, error: %v", message.ID, markErr)
		}
		return nil
	}

	// 5. 执行邮件转发
	if err := p.forwardEmail(ctx, message, target.Email); err != nil {
		tx.Rollback()
		logger.ErrorF(ctx, "邮件转发失败, message_id: %s, target_email: %s, error: %v",
			message.ID, target.Email, err)

		// 记录失败日志
		p.logForwardingResult(ctx, message, parsedSubject.Keyword, parsedSubject.TargetName, target.Email, false, err.Error())

		// 不要标记为已读，以便重试
		return fmt.Errorf("邮件转发失败: %w", err)
	}

	// 6. 在事务中记录成功日志
	if err := p.logForwardingResultInTx(ctx, tx, message, parsedSubject.Keyword, parsedSubject.TargetName, target.Email, true, ""); err != nil {
		tx.Rollback()
		logger.ErrorF(ctx, "记录转发日志失败: %v", err)
		return fmt.Errorf("记录转发日志失败: %w", err)
	}

	// 7. 提交事务
	if err := tx.Commit().Error; err != nil {
		logger.ErrorF(ctx, "提交事务失败: %v", err)
		return fmt.Errorf("提交事务失败: %w", err)
	}

	// 8. 事务成功后标记邮件为已读
	if err := p.gmailClient.MarkAsRead(ctx, message.ID); err != nil {
		logger.ErrorF(ctx, "标记邮件为已读失败, message_id: %s, error: %v", message.ID, err)
		// 这里不返回错误，因为转发已经成功
	}

	logger.InfoF(ctx, "邮件处理成功, message_id: %s, keyword: %s, target_name: %s, target_email: %s",
		message.ID, parsedSubject.Keyword, parsedSubject.TargetName, target.Email)

	return nil
}

// parseEmailSubject 解析邮件主题
// 支持格式: [keyword] - [target_name] 或 keyword - target_name
func (p *EmailProcessor) parseEmailSubject(subject string) (*interfaces.ParsedSubject, error) {
	if subject == "" {
		return nil, fmt.Errorf("邮件主题为空")
	}

	// 使用规则引擎解析主题
	return p.ruleEngine.ParseSubject(subject)
}

// validateKeyword 验证关键词是否存在且有效
func (p *EmailProcessor) validateKeyword(ctx context.Context, keyword string) error {
	keywordModel, err := p.keywordRepo.GetByKeyword(ctx, keyword)
	if err != nil {
		return fmt.Errorf("查询关键词失败: %w", err)
	}

	if keywordModel == nil {
		return fmt.Errorf("关键词不存在: %s", keyword)
	}

	if !keywordModel.IsEnabled() {
		return fmt.Errorf("关键词已被禁用: %s", keyword)
	}

	return nil
}

// getForwardTarget 在事务中获取转发目标
func (p *EmailProcessor) getForwardTarget(ctx context.Context, tx *gorm.DB, targetName string) (*models.ForwardTarget, error) {
	// 在事务中查询目标
	var target models.ForwardTarget
	if err := tx.Where("name = ?", targetName).First(&target).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("转发目标不存在: %s", targetName)
		}
		return nil, fmt.Errorf("查询转发目标失败: %w", err)
	}

	if !target.IsEnabled() {
		return nil, fmt.Errorf("转发目标已被禁用: %s", targetName)
	}

	return &target, nil
}

// forwardEmail 执行邮件转发
func (p *EmailProcessor) forwardEmail(ctx context.Context, message *gmail.MessageInfo, targetEmail string) error {
	forwardOptions := gmail.ForwardOptions{
		ToEmails:           []string{targetEmail},
		SubjectPrefix:      "Fwd:",
		IncludeOriginal:    true,
		IncludeAttachments: true,
		CustomMessage:      "此邮件通过MailMind自动转发系统转发。",
	}

	if err := p.gmailClient.ForwardMessage(ctx, message.ID, forwardOptions); err != nil {
		return fmt.Errorf("Gmail转发API调用失败: %w", err)
	}

	return nil
}

// logForwardingResult 记录转发结果（非事务）
func (p *EmailProcessor) logForwardingResult(ctx context.Context, message *gmail.MessageInfo, keyword, targetName, targetEmail string, success bool, errorMsg string) {
	logEntry := models.LogEntry{
		OriginalSubject: message.Subject,
		Keyword:         keyword,
		TargetName:      targetName,
		TargetEmail:     targetEmail,
		Success:         success,
		ErrorMessage:    errorMsg,
	}

	forwardLog := models.NewForwardLog(logEntry)
	if err := p.logRepo.Create(ctx, forwardLog); err != nil {
		logger.ErrorF(ctx, "记录转发日志失败, message_id: %s, error: %v", message.ID, err)
	}
}

// logForwardingResultInTx 在事务中记录转发结果
func (p *EmailProcessor) logForwardingResultInTx(ctx context.Context, tx *gorm.DB, message *gmail.MessageInfo, keyword, targetName, targetEmail string, success bool, errorMsg string) error {
	logEntry := models.LogEntry{
		OriginalSubject: message.Subject,
		Keyword:         keyword,
		TargetName:      targetName,
		TargetEmail:     targetEmail,
		Success:         success,
		ErrorMessage:    errorMsg,
	}

	forwardLog := models.NewForwardLog(logEntry)
	if err := tx.Create(forwardLog).Error; err != nil {
		return fmt.Errorf("在事务中创建转发日志失败: %w", err)
	}

	return nil
}

// cleanup 清理资源
func (p *EmailProcessor) cleanup(ctx context.Context) {
	if p.gmailClient != nil {
		if err := p.gmailClient.Close(); err != nil {
			logger.ErrorF(ctx, "关闭Gmail客户端失败: %v", err)
		}
	}
}
