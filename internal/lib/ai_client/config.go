package ai_client

// Config 是AI客户端的配置
type Config struct {
	// BaseURL 是AI服务的基础URL
	BaseURL string

	// Timeout 是请求超时时间（秒）
	// 默认为10秒
	Timeout int

	// MaxRetries 是请求失败时的最大重试次数
	// 默认为3次
	MaxRetries int
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		BaseURL:    "",
		Timeout:    10, // 10秒超时
		MaxRetries: 3,  // 最多重试3次
	}
}

// NewConfig 创建一个新的配置
func NewConfig(baseURL string) *Config {
	config := DefaultConfig()
	config.BaseURL = baseURL
	return config
}
