package config

import (
	"time"

	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	MySQLConf      MySQLConfig
	AuthConf       AuthConfig
	Timezone       string
	APIKey         string
	ModelConf      ModelConfig
	AppBaseService AppBaseService
	WriterService  WriterService
	AssistantModel AssistantModel
	LLMApi         LLMApi
	ZhiZhiService  ZhiZhiService
}

type AppBaseService struct {
	URL string
}

type WriterService struct {
	URL string
}

type ZhiZhiService struct {
	URL   string
	Token string
}

type MySQLConfig struct {
	Host            string
	Port            int
	Database        string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int
}

type AuthConfig struct {
	AccessSecret string
	ExpireHours  int
	TokenType    string
}

type ModelConfig struct {
	ModelUrl         string
	LongBookModalUrl string
	StoriesModelUrl  string
	FuncDeployUrl    string
	AiReoptimizeUrl  string
}

type AssistantModel map[string]*AssistantModelInfo

type AssistantModelInfo struct {
	Model  string
	Region string
}

func (p AssistantModel) GetByModel(model string) *AssistantModelInfo {
	for k, info := range p {
		if k == model {
			return info
		}
	}
	return nil
}

type LLMApi map[string]*LLMApiConfig

type LLMApiConfig struct {
	Key string
	Url string
}

func (p LLMApi) GetByRegion(s string) *LLMApiConfig {
	for k, info := range p {
		if k == s {
			return info
		}
	}
	return nil
}

var GlobalConfig *Config
var TimeZoneLocation *time.Location

func Now() time.Time {
	return time.Now().In(TimeZoneLocation)
}

func FormatTime(t time.Time) string {
	return t.Format(time.DateTime)
}

func FormatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return FormatTime(*t)
}
