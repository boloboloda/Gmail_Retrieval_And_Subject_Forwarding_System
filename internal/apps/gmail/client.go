package gmail

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/googleapi"
)

// GmailClient Gmail API客户端封装
type GmailClient struct {
	authClient  *Client
	service     *gmail.Service
	userID      string // 默认为"me"表示当前认证用户
	rateLimiter *RateLimiter
	mu          sync.RWMutex
}

// MessageInfo 邮件信息结构
type MessageInfo struct {
	ID          string
	ThreadID    string
	Subject     string
	From        string
	To          []string
	Date        time.Time
	Body        string
	HTMLBody    string
	Labels      []string
	IsUnread    bool
	Attachments []*AttachmentInfo
	Processed   bool
}

// AttachmentInfo 附件信息结构
type AttachmentInfo struct {
	ID       string
	Filename string
	MimeType string
	Size     int64
	Data     []byte
}

// SearchOptions 邮件搜索选项
type SearchOptions struct {
	Query         string            // Gmail搜索查询语法
	MaxResults    int64             // 最大结果数，默认10
	PageToken     string            // 分页标记
	FromEmail     string            // 发件人过滤
	ToEmail       string            // 收件人过滤
	Subject       string            // 主题过滤
	DateAfter     *time.Time        // 日期过滤(之后)
	DateBefore    *time.Time        // 日期过滤(之前)
	HasAttachment bool              // 是否有附件
	CustomFilters map[string]string // 自定义过滤器
}

// ForwardOptions 邮件转发选项
type ForwardOptions struct {
	ToEmails           []string // 转发目标邮箱
	SubjectPrefix      string   // 主题前缀
	IncludeOriginal    bool     // 是否包含原始邮件
	IncludeAttachments bool     // 是否包含附件
	CustomMessage      string   // 自定义消息
}

// RateLimiter Gmail API速率限制器
type RateLimiter struct {
	mu           sync.Mutex
	lastRequest  time.Time
	requestCount int
	backoffTime  time.Duration
	maxRetries   int
}

// ProcessingStatus 处理状态
type ProcessingStatus string

const (
	StatusUnprocessed ProcessingStatus = "unprocessed"
	StatusProcessing  ProcessingStatus = "processing"
	StatusProcessed   ProcessingStatus = "processed"
	StatusFailed      ProcessingStatus = "failed"
)

// NewGmailClient 创建新的Gmail客户端
func NewGmailClient(ctx context.Context) (*GmailClient, error) {
	// 创建OAuth认证客户端
	authClient, err := NewClient(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("创建OAuth客户端失败: %w", err)
	}

	client := &GmailClient{
		authClient:  authClient,
		service:     authClient.GetGmailService(),
		userID:      "me", // 使用当前认证用户
		rateLimiter: NewRateLimiter(),
	}

	return client, nil
}

// GetProfile 获取用户邮箱信息
func (c *GmailClient) GetProfile(ctx context.Context) (*gmail.Profile, error) {
	result, err := c.withRateLimit(func() (interface{}, error) {
		return c.service.Users.GetProfile(c.userID).Context(ctx).Do()
	})
	if err != nil {
		return nil, fmt.Errorf("获取用户邮箱信息失败: %w", err)
	}
	return result.(*gmail.Profile), nil
}

// SearchMessages 搜索邮件
func (c *GmailClient) SearchMessages(ctx context.Context, options SearchOptions) ([]*MessageInfo, string, error) {
	if options.MaxResults == 0 {
		options.MaxResults = 10 // 默认返回10条
	}

	// 构建搜索请求
	listCall := c.service.Users.Messages.List(c.userID).Q(options.Query).MaxResults(options.MaxResults)
	if options.PageToken != "" {
		listCall = listCall.PageToken(options.PageToken)
	}

	// 执行搜索
	result, err := c.withRateLimit(func() (interface{}, error) {
		return listCall.Context(ctx).Do()
	})
	if err != nil {
		return nil, "", fmt.Errorf("搜索邮件失败: %w", err)
	}
	response := result.(*gmail.ListMessagesResponse)

	// 如果没有找到邮件
	if len(response.Messages) == 0 {
		return []*MessageInfo{}, response.NextPageToken, nil
	}

	// 获取邮件详细信息
	messages := make([]*MessageInfo, 0, len(response.Messages))
	for _, msg := range response.Messages {
		messageInfo, err := c.getMessage(ctx, msg.Id)
		if err != nil {
			log.Printf("警告: 获取邮件详情失败 (ID: %s): %v", msg.Id, err)
			continue
		}
		messages = append(messages, messageInfo)
	}

	return messages, response.NextPageToken, nil
}

// GetMessage 根据ID获取邮件详情
func (c *GmailClient) GetMessage(ctx context.Context, messageID string) (*MessageInfo, error) {
	return c.getMessage(ctx, messageID)
}

// getMessage 内部方法：获取邮件详情
func (c *GmailClient) getMessage(ctx context.Context, messageID string) (*MessageInfo, error) {
	result, err := c.withRateLimit(func() (interface{}, error) {
		return c.service.Users.Messages.Get(c.userID, messageID).Context(ctx).Do()
	})
	if err != nil {
		return nil, fmt.Errorf("获取邮件详情失败: %w", err)
	}
	message := result.(*gmail.Message)

	messageInfo := &MessageInfo{
		ID:       message.Id,
		ThreadID: message.ThreadId,
		Labels:   message.LabelIds,
		IsUnread: c.isUnread(message.LabelIds),
	}

	// 解析邮件头信息
	if message.Payload != nil {
		c.parseHeaders(message.Payload.Headers, messageInfo)
		messageInfo.Body, messageInfo.HTMLBody = c.extractBodies(message.Payload)
		messageInfo.Attachments = c.extractAttachments(ctx, message.Payload, messageID)
	}

	return messageInfo, nil
}

// parseHeaders 解析邮件头信息
func (c *GmailClient) parseHeaders(headers []*gmail.MessagePartHeader, info *MessageInfo) {
	for _, header := range headers {
		switch strings.ToLower(header.Name) {
		case "subject":
			info.Subject = header.Value
		case "from":
			info.From = header.Value
		case "to":
			info.To = strings.Split(header.Value, ",")
			// 清理收件人列表
			for i, to := range info.To {
				info.To[i] = strings.TrimSpace(to)
			}
		case "date":
			if date, err := time.Parse(time.RFC1123Z, header.Value); err == nil {
				info.Date = date
			} else if date, err := time.Parse("Mon, 2 Jan 2006 15:04:05 -0700", header.Value); err == nil {
				info.Date = date
			}
		}
	}
}

// extractBodies 提取邮件正文(文本和HTML)
func (c *GmailClient) extractBodies(payload *gmail.MessagePart) (textBody, htmlBody string) {
	if payload.Body != nil && payload.Body.Data != "" {
		decodedData, err := base64.URLEncoding.DecodeString(payload.Body.Data)
		if err == nil {
			if strings.Contains(payload.MimeType, "text/html") {
				return "", string(decodedData)
			}
			return string(decodedData), ""
		}
	}

	// 如果是多部分邮件，递归查找文本和HTML部分
	if payload.Parts != nil {
		for _, part := range payload.Parts {
			if strings.Contains(part.MimeType, "text/plain") && part.Body != nil && part.Body.Data != "" {
				if decodedData, err := base64.URLEncoding.DecodeString(part.Body.Data); err == nil {
					textBody = string(decodedData)
				}
			} else if strings.Contains(part.MimeType, "text/html") && part.Body != nil && part.Body.Data != "" {
				if decodedData, err := base64.URLEncoding.DecodeString(part.Body.Data); err == nil {
					htmlBody = string(decodedData)
				}
			}
			// 递归查找
			if partText, partHTML := c.extractBodies(part); partText != "" || partHTML != "" {
				if textBody == "" {
					textBody = partText
				}
				if htmlBody == "" {
					htmlBody = partHTML
				}
			}
		}
	}

	return textBody, htmlBody
}

// extractBody 提取邮件正文 (向后兼容)
func (c *GmailClient) extractBody(payload *gmail.MessagePart) string {
	textBody, _ := c.extractBodies(payload)
	return textBody
}

// isUnread 检查邮件是否未读
func (c *GmailClient) isUnread(labelIds []string) bool {
	for _, label := range labelIds {
		if label == "UNREAD" {
			return true
		}
	}
	return false
}

// SearchUnreadMessages 搜索未读邮件
func (c *GmailClient) SearchUnreadMessages(ctx context.Context, maxResults int64) ([]*MessageInfo, error) {
	options := SearchOptions{
		Query:      "is:unread",
		MaxResults: maxResults,
	}
	messages, _, err := c.SearchMessages(ctx, options)
	return messages, err
}

// MarkAsRead 标记邮件为已读
func (c *GmailClient) MarkAsRead(ctx context.Context, messageID string) error {
	modifyRequest := &gmail.ModifyMessageRequest{
		RemoveLabelIds: []string{"UNREAD"},
	}

	_, err := c.withRateLimitContext(ctx, func() (interface{}, error) {
		return c.service.Users.Messages.Modify(c.userID, messageID, modifyRequest).Context(ctx).Do()
	})
	if err != nil {
		return fmt.Errorf("标记邮件为已读失败: %w", err)
	}

	return nil
}

// RefreshAuth 刷新认证令牌
func (c *GmailClient) RefreshAuth(ctx context.Context) error {
	if err := c.authClient.RefreshToken(ctx); err != nil {
		return fmt.Errorf("刷新认证令牌失败: %w", err)
	}

	// 更新服务实例
	c.service = c.authClient.GetGmailService()
	return nil
}

// IsAuthValid 检查认证是否有效
func (c *GmailClient) IsAuthValid() (bool, error) {
	return c.authClient.IsTokenValid()
}

// extractAttachments 提取邮件附件
func (c *GmailClient) extractAttachments(ctx context.Context, payload *gmail.MessagePart, messageID string) []*AttachmentInfo {
	var attachments []*AttachmentInfo

	if payload.Parts != nil {
		for _, part := range payload.Parts {
			if part.Filename != "" && part.Body != nil && part.Body.AttachmentId != "" {
				attachment := &AttachmentInfo{
					ID:       part.Body.AttachmentId,
					Filename: part.Filename,
					MimeType: part.MimeType,
					Size:     part.Body.Size,
				}

				// 获取附件数据
				if attachmentData, err := c.getAttachmentData(ctx, messageID, part.Body.AttachmentId); err == nil {
					attachment.Data = attachmentData
				}

				attachments = append(attachments, attachment)
			}

			// 递归查找附件
			if subAttachments := c.extractAttachments(ctx, part, messageID); len(subAttachments) > 0 {
				attachments = append(attachments, subAttachments...)
			}
		}
	}

	return attachments
}

// getAttachmentData 获取附件数据
func (c *GmailClient) getAttachmentData(ctx context.Context, messageID, attachmentID string) ([]byte, error) {
	attachment, err := c.withRateLimit(func() (interface{}, error) {
		return c.service.Users.Messages.Attachments.Get(c.userID, messageID, attachmentID).Context(ctx).Do()
	})
	if err != nil {
		return nil, fmt.Errorf("获取附件数据失败: %w", err)
	}

	attachmentData := attachment.(*gmail.MessagePartBody)
	decodedData, err := base64.URLEncoding.DecodeString(attachmentData.Data)
	if err != nil {
		return nil, fmt.Errorf("解码附件数据失败: %w", err)
	}

	return decodedData, nil
}

// ForwardMessage 转发邮件
func (c *GmailClient) ForwardMessage(ctx context.Context, messageID string, options ForwardOptions) error {
	// 获取原始邮件
	originalMessage, err := c.GetMessage(ctx, messageID)
	if err != nil {
		return fmt.Errorf("获取原始邮件失败: %w", err)
	}

	// 构建转发邮件
	forwardedMessage, err := c.buildForwardedMessage(originalMessage, options)
	if err != nil {
		return fmt.Errorf("构建转发邮件失败: %w", err)
	}

	// 发送转发邮件
	_, err = c.withRateLimit(func() (interface{}, error) {
		return c.service.Users.Messages.Send(c.userID, forwardedMessage).Context(ctx).Do()
	})
	if err != nil {
		return fmt.Errorf("发送转发邮件失败: %w", err)
	}

	return nil
}

// buildForwardedMessage 构建转发邮件
func (c *GmailClient) buildForwardedMessage(original *MessageInfo, options ForwardOptions) (*gmail.Message, error) {
	// 构建邮件头
	headers := map[string]string{
		"To":      strings.Join(options.ToEmails, ", "),
		"Subject": c.buildForwardSubject(original.Subject, options.SubjectPrefix),
	}

	// 构建邮件正文
	body := c.buildForwardBody(original, options)

	// 创建邮件
	message := &gmail.Message{}

	// 构建RFC 2822格式的邮件
	var emailBuilder strings.Builder

	// 添加头部
	for key, value := range headers {
		emailBuilder.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	if options.IncludeAttachments && len(original.Attachments) > 0 {
		// 多部分邮件
		boundary := fmt.Sprintf("boundary_%d", time.Now().UnixNano())
		emailBuilder.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary))
		emailBuilder.WriteString("\r\n")

		// 正文部分
		emailBuilder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		emailBuilder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		emailBuilder.WriteString("\r\n")
		emailBuilder.WriteString(body)
		emailBuilder.WriteString("\r\n")

		// 附件部分
		for _, attachment := range original.Attachments {
			emailBuilder.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			emailBuilder.WriteString(fmt.Sprintf("Content-Type: %s\r\n", attachment.MimeType))
			emailBuilder.WriteString("Content-Transfer-Encoding: base64\r\n")
			emailBuilder.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", attachment.Filename))
			emailBuilder.WriteString("\r\n")
			emailBuilder.WriteString(base64.StdEncoding.EncodeToString(attachment.Data))
			emailBuilder.WriteString("\r\n")
		}

		emailBuilder.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else {
		// 纯文本邮件
		emailBuilder.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		emailBuilder.WriteString("\r\n")
		emailBuilder.WriteString(body)
	}

	// 编码邮件内容
	message.Raw = base64.URLEncoding.EncodeToString([]byte(emailBuilder.String()))

	return message, nil
}

// buildForwardSubject 构建转发邮件主题
func (c *GmailClient) buildForwardSubject(originalSubject, prefix string) string {
	if prefix == "" {
		prefix = "Fwd:"
	}

	if strings.HasPrefix(originalSubject, "Fwd:") || strings.HasPrefix(originalSubject, "FWD:") {
		return originalSubject
	}

	return fmt.Sprintf("%s %s", prefix, originalSubject)
}

// buildForwardBody 构建转发邮件正文
func (c *GmailClient) buildForwardBody(original *MessageInfo, options ForwardOptions) string {
	var bodyBuilder strings.Builder

	// 自定义消息
	if options.CustomMessage != "" {
		bodyBuilder.WriteString(options.CustomMessage)
		bodyBuilder.WriteString("\n\n")
	}

	if options.IncludeOriginal {
		bodyBuilder.WriteString("---------- Forwarded message ---------\n")
		bodyBuilder.WriteString(fmt.Sprintf("From: %s\n", original.From))
		bodyBuilder.WriteString(fmt.Sprintf("Date: %s\n", original.Date.Format("Mon, Jan 2, 2006 at 3:04 PM")))
		bodyBuilder.WriteString(fmt.Sprintf("Subject: %s\n", original.Subject))
		bodyBuilder.WriteString(fmt.Sprintf("To: %s\n", strings.Join(original.To, ", ")))
		bodyBuilder.WriteString("\n")

		// 添加原始邮件正文
		if original.Body != "" {
			// 解码base64编码的正文
			if decodedBody, err := base64.URLEncoding.DecodeString(original.Body); err == nil {
				bodyBuilder.WriteString(string(decodedBody))
			} else {
				bodyBuilder.WriteString(original.Body)
			}
		}
	}

	return bodyBuilder.String()
}

// NewRateLimiter 创建新的速率限制器
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		maxRetries:  5,
		backoffTime: 5 * time.Second,
	}
}

// withRateLimit 使用速率限制执行API调用，支持上下文取消
func (c *GmailClient) withRateLimit(apiCall func() (interface{}, error)) (interface{}, error) {
	return c.withRateLimitContext(context.Background(), apiCall)
}

// withRateLimitContext 使用速率限制执行API调用，支持上下文取消
func (c *GmailClient) withRateLimitContext(ctx context.Context, apiCall func() (interface{}, error)) (interface{}, error) {
	c.rateLimiter.mu.Lock()
	defer c.rateLimiter.mu.Unlock()

	var result interface{}
	var err error
	retries := 0

	for retries <= c.rateLimiter.maxRetries {
		// 检查上下文是否已取消
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// 检查是否需要等待
		if timeSinceLastRequest := time.Since(c.rateLimiter.lastRequest); timeSinceLastRequest < c.rateLimiter.backoffTime {
			sleepTime := c.rateLimiter.backoffTime - timeSinceLastRequest

			// 使用上下文感知的睡眠
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(sleepTime):
			}
		}

		// 执行API调用
		c.rateLimiter.lastRequest = time.Now()
		c.rateLimiter.requestCount++

		result, err = apiCall()

		// 检查是否遇到速率限制错误
		if googleAPIError, ok := err.(*googleapi.Error); ok {
			if googleAPIError.Code == 429 || googleAPIError.Code == 403 {
				retries++

				// 更温和的退避策略 - 限制最大等待时间为10秒
				backoffDuration := time.Duration(retries) * 2 * time.Second
				if backoffDuration > 10*time.Second {
					backoffDuration = 10 * time.Second
				}

				c.rateLimiter.backoffTime = backoffDuration

				log.Printf("遇到API速率限制，等待 %v 后重试 (第 %d 次重试)", backoffDuration, retries)

				// 使用上下文感知的睡眠
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(backoffDuration):
				}
				continue
			}
		}

		// 如果没有错误或不是速率限制错误，跳出循环
		break
	}

	// 重置退避时间（成功调用后）
	if err == nil {
		c.rateLimiter.backoffTime = time.Second
	}

	if retries > c.rateLimiter.maxRetries {
		return nil, fmt.Errorf("API调用失败，已达到最大重试次数: %w", err)
	}

	return result, err
}

// GetRateLimitStats 获取速率限制统计信息
func (c *GmailClient) GetRateLimitStats() (requestCount int, lastRequest time.Time, backoffTime time.Duration) {
	c.rateLimiter.mu.Lock()
	defer c.rateLimiter.mu.Unlock()

	return c.rateLimiter.requestCount, c.rateLimiter.lastRequest, c.rateLimiter.backoffTime
}

// ResetRateLimitStats 重置速率限制统计信息
func (c *GmailClient) ResetRateLimitStats() {
	c.rateLimiter.mu.Lock()
	defer c.rateLimiter.mu.Unlock()

	c.rateLimiter.requestCount = 0
	c.rateLimiter.lastRequest = time.Time{}
	c.rateLimiter.backoffTime = time.Second
}

// Close 关闭客户端（清理资源）
func (c *GmailClient) Close() error {
	// 这里可以添加任何需要清理的资源
	log.Println("Gmail客户端已关闭")
	return nil
}
