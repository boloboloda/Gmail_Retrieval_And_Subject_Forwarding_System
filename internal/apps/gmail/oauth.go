package gmail

import (
	"context"
	"encoding/json"
	"fmt"
	"gmail-system/internal/config"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

// 移除常量，改为从配置读取

// OAuthConfig OAuth2.0 配置结构
type OAuthConfig struct {
	CredentialsPath string
	TokenPath       string
	Scopes          []string
}

// Client Gmail OAuth客户端
type Client struct {
	config       *oauth2.Config
	tokenPath    string
	httpClient   *http.Client
	gmailService *gmail.Service
}

// NewOAuthConfig 创建新的OAuth配置
func NewOAuthConfig() *OAuthConfig {
	// 从配置文件读取Gmail配置
	gmailConfig := config.Config.Gmail

	var baseDir string
	var err error

	// 根据环境配置决定基础目录
	if config.Config.App.Env == "development" || config.Config.App.Env == "testing" {
		// 测试/开发环境：使用当前项目目录
		baseDir, err = os.Getwd()
		if err != nil {
			log.Printf("警告: 无法获取当前目录，使用当前目录: %v", err)
			baseDir = "."
		}
		log.Printf("开发/测试环境: 使用项目目录作为配置基础路径: %s", baseDir)
	} else {
		// 生产环境：使用用户home目录
		baseDir, err = os.UserHomeDir()
		if err != nil {
			log.Printf("警告: 无法获取用户home目录，使用当前目录: %v", err)
			baseDir = "."
		}
		log.Printf("生产环境: 使用用户home目录作为配置基础路径: %s", baseDir)
	}

	// 构建配置目录路径
	configDir := filepath.Join(baseDir, gmailConfig.ConfigDir)

	// 确保配置目录存在
	if err := os.MkdirAll(configDir, 0700); err != nil {
		log.Printf("警告: 无法创建配置目录 %s，使用当前目录: %v", configDir, err)
		configDir = "."
	} else {
		log.Printf("配置目录已创建/确认存在: %s", configDir)
	}

	// 处理Scopes，如果配置为空则使用默认值
	scopes := gmailConfig.Scopes
	if len(scopes) == 0 {
		scopes = []string{gmail.GmailReadonlyScope} // 默认只读权限
	}

	tokenPath := filepath.Join(configDir, gmailConfig.TokenFile)
	credentialsPath := filepath.Join(configDir, gmailConfig.CredentialsFile)

	return &OAuthConfig{
		CredentialsPath: credentialsPath, // 凭证文件路径从配置读取
		TokenPath:       tokenPath,       // 令牌文件路径
		Scopes:          scopes,
	}
}

// NewClient 创建新的Gmail OAuth客户端
func NewClient(ctx context.Context, config *OAuthConfig) (*Client, error) {
	if config == nil {
		config = NewOAuthConfig()
	}

	// 读取凭证文件
	credentials, err := os.ReadFile(config.CredentialsPath)
	if err != nil {
		return nil, fmt.Errorf("无法读取凭证文件 %s: %w", config.CredentialsPath, err)
	}

	// 解析OAuth2配置
	oauthConfig, err := google.ConfigFromJSON(credentials, config.Scopes...)
	if err != nil {
		return nil, fmt.Errorf("无法解析凭证文件: %w", err)
	}

	client := &Client{
		config:    oauthConfig,
		tokenPath: config.TokenPath,
	}

	// 获取HTTP客户端
	httpClient, err := client.getHTTPClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("无法获取HTTP客户端: %w", err)
	}
	client.httpClient = httpClient

	// 创建Gmail服务
	gmailService, err := gmail.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("无法创建Gmail服务: %w", err)
	}
	client.gmailService = gmailService

	return client, nil
}

// GetGmailService 获取Gmail服务实例
func (c *Client) GetGmailService() *gmail.Service {
	return c.gmailService
}

// GetHTTPClient 获取HTTP客户端
func (c *Client) GetHTTPClient() *http.Client {
	return c.httpClient
}

// getHTTPClient 获取或创建OAuth2 HTTP客户端
func (c *Client) getHTTPClient(ctx context.Context) (*http.Client, error) {
	// 尝试从文件加载令牌
	token, err := c.tokenFromFile()
	if err != nil {
		log.Printf("无法从文件加载令牌，需要重新授权: %v", err)
		// 通过Web获取新令牌
		token, err = c.getTokenFromWeb(ctx)
		if err != nil {
			return nil, fmt.Errorf("无法获取授权令牌: %w", err)
		}
		// 保存令牌到文件
		if err := c.saveToken(token); err != nil {
			log.Printf("警告: 无法保存令牌到文件: %v", err)
		}
	}

	return c.config.Client(ctx, token), nil
}

// getTokenFromWeb 通过Web获取授权令牌
func (c *Client) getTokenFromWeb(ctx context.Context) (*oauth2.Token, error) {
	authURL := c.config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("请访问以下URL完成授权，然后输入授权码:\n%v\n", authURL)

	var authCode string
	fmt.Print("授权码: ")
	if _, err := fmt.Scan(&authCode); err != nil {
		return nil, fmt.Errorf("无法读取授权码: %w", err)
	}

	token, err := c.config.Exchange(ctx, authCode)
	if err != nil {
		return nil, fmt.Errorf("无法交换授权码获取令牌: %w", err)
	}

	return token, nil
}

// tokenFromFile 从文件加载令牌
func (c *Client) tokenFromFile() (*oauth2.Token, error) {
	file, err := os.Open(c.tokenPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	token := &oauth2.Token{}
	err = json.NewDecoder(file).Decode(token)
	return token, err
}

// saveToken 将令牌保存到文件
func (c *Client) saveToken(token *oauth2.Token) error {
	fmt.Printf("正在保存令牌到文件: %s\n", c.tokenPath)

	// 确保目录存在
	dir := filepath.Dir(c.tokenPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("无法创建令牌目录: %w", err)
	}

	file, err := os.OpenFile(c.tokenPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("无法创建令牌文件: %w", err)
	}
	defer file.Close()

	return json.NewEncoder(file).Encode(token)
}

// RefreshToken 刷新访问令牌
func (c *Client) RefreshToken(ctx context.Context) error {
	// 从文件加载当前令牌
	token, err := c.tokenFromFile()
	if err != nil {
		return fmt.Errorf("无法加载令牌: %w", err)
	}

	// 检查令牌是否需要刷新
	if token.Valid() {
		log.Println("令牌仍然有效，无需刷新")
		return nil
	}

	// 使用OAuth2配置刷新令牌
	tokenSource := c.config.TokenSource(ctx, token)
	newToken, err := tokenSource.Token()
	if err != nil {
		return fmt.Errorf("无法刷新令牌: %w", err)
	}

	// 保存新令牌
	if err := c.saveToken(newToken); err != nil {
		return fmt.Errorf("无法保存刷新后的令牌: %w", err)
	}

	// 更新HTTP客户端
	c.httpClient = c.config.Client(ctx, newToken)

	// 重新创建Gmail服务
	gmailService, err := gmail.NewService(ctx, option.WithHTTPClient(c.httpClient))
	if err != nil {
		return fmt.Errorf("无法重新创建Gmail服务: %w", err)
	}
	c.gmailService = gmailService

	log.Println("令牌刷新成功")
	return nil
}

// IsTokenValid 检查令牌是否有效
func (c *Client) IsTokenValid() (bool, error) {
	token, err := c.tokenFromFile()
	if err != nil {
		return false, err
	}
	return token.Valid(), nil
}

// RevokeToken 撤销令牌
func (c *Client) RevokeToken(ctx context.Context) error {
	token, err := c.tokenFromFile()
	if err != nil {
		return fmt.Errorf("无法加载令牌: %w", err)
	}

	// 撤销令牌
	revokeURL := fmt.Sprintf("https://oauth2.googleapis.com/revoke?token=%s", token.AccessToken)
	resp, err := http.Post(revokeURL, "application/x-www-form-urlencoded", nil)
	if err != nil {
		return fmt.Errorf("无法撤销令牌: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("撤销令牌失败，状态码: %d", resp.StatusCode)
	}

	// 删除本地令牌文件
	if err := os.Remove(c.tokenPath); err != nil && !os.IsNotExist(err) {
		log.Printf("警告: 无法删除令牌文件: %v", err)
	}

	log.Println("令牌撤销成功")
	return nil
}
