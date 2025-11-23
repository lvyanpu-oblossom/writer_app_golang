package zhizhiclient

// Config
type Config struct {
	// BaseURL 是基础URL
	BaseURL string

	Token string

	// Timeout 是请求超时时间（秒）
	Timeout int

	// MaxRetries 是请求失败时的最大重试次数
	MaxRetries int
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		BaseURL:    "",
		Timeout:    60, // 60秒超时
		MaxRetries: 1,  // 最多重试
	}
}

// NewConfig 创建一个新的配置
func NewConfig(baseURL string, token string) *Config {
	config := DefaultConfig()
	config.BaseURL = baseURL
	config.Token = token
	return config
}
