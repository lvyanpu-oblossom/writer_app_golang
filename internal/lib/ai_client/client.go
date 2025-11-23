package ai_client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/util"
)

// AIClient 是AI第三方接口的客户端封装
type AIClient struct {
	Config *Config // 客户端配置
}

// NewAIClient 创建一个新的AI客户端
func NewAIClient(baseURL string) *AIClient {
	return &AIClient{
		Config: NewConfig(baseURL),
	}
}

// NewAIClientWithConfig 使用自定义配置创建一个新的AI客户端
func NewAIClientWithConfig(config *Config) *AIClient {
	if config == nil {
		config = DefaultConfig()
	}
	return &AIClient{
		Config: config,
	}
}

// sendRequest 发送HTTP请求并解析响应
// method: HTTP方法（GET, POST等）
// path: API路径（不包含BaseURL）
// reqBody: 请求体（将被序列化为JSON）
// respBody: 响应体（将被反序列化，必须是指针类型）
func (c *AIClient) sendRequest(method, path string, reqBody, respBody interface{}, ctx context.Context) error {
	token := middleware.GetToken(ctx)
	if token == "" {
		return errors.New("token is empty")
	}

	fmt.Println("token => ", token)

	token = "Bearer " + token

	// 构建请求URL
	url := fmt.Sprintf("%s%s", c.Config.BaseURL, path)

	fmt.Println(fmt.Sprintf("sendRequest url => %s, req => %s ", url, util.JsonString(reqBody)))

	// 创建HTTP客户端
	httpClient := util.NewHttpClient(method, url)

	if token != "" {
		httpClient.SetHeader("Authorization", token)
	}

	// 设置请求头
	httpClient.SetHeader("Accept", "application/json")

	// 如果有请求体，设置为JSON
	if reqBody != nil {
		httpClient.SetJSONBody(reqBody)
	}

	// 发送请求
	respData, statusCode, err := httpClient.Send()

	if err != nil {
		return err
	}

	if statusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d, response: %s", statusCode, string(respData))
	}

	// 如果需要解析响应
	if respBody != nil && respData != nil {
		if err := json.Unmarshal(respData, respBody); err != nil {
			return errors.New("failed to unmarshal response")
		}
	}

	fmt.Println(fmt.Sprintf("sendResponse respBody => %s, respData => %s ", util.JsonString(respBody), util.JsonString(respData)))

	return nil
}

// GenerateWorldSettingsRequest 生成世界设定的请求参数
type GenerateWorldSettingsRequest struct {
	CallbackUrl string `json:"callback_url"` // 回调地址
	Query       string `json:"query"`        // 用户的任何期望的描述
}

// GenerateWorldSettingsResponse 生成世界设定的响应
type GenerateWorldSettingsResponse struct {
	WorldSetting string `json:"world_setting"` // 生成的世界设定
}

// GenerateWorldSettings 生成世界设定
// 基于用户的任何需求内容，生成世界设定
func (c *AIClient) GenerateWorldSettings(req *GenerateWorldSettingsRequest, ctx context.Context) (*GenerateWorldSettingsResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	if req.Query == "" {
		return nil, errors.New("query cannot be empty")
	}

	resp := &GenerateWorldSettingsResponse{}
	err := c.sendRequest(http.MethodPost, "/deduce/init/generate_world_settings", req, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GenerateSectionsRequest 生成故事阶段的请求参数
type GenerateSectionsRequest struct {
	WorldSetting string `json:"world_setting"` // 世界设定
	CallbackUrl  string `json:"callback_url"`  // 回调地址
}

// GenerateSectionsResponse 生成故事阶段的响应
type GenerateSectionsResponse struct {
	StorySections []string `json:"story_sections"` // 故事的所有阶段描述
}

// GenerateSections 生成故事阶段
// 基于世界设定生成多个故事阶段
func (c *AIClient) GenerateSections(req *GenerateSectionsRequest, ctx context.Context) (*GenerateSectionsResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	if req.WorldSetting == "" {
		return nil, errors.New("world_setting cannot be empty")
	}

	resp := &GenerateSectionsResponse{}
	err := c.sendRequest(http.MethodPost, "/deduce/init/generate_sections", req, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// GenerateSectionOutlinesRequest 生成卷纲/篇纲的请求参数
type GenerateSectionOutlinesRequest struct {
	WorldSetting  interface{} `json:"world_setting"`  // 世界设定
	StorySections interface{} `json:"story_sections"` // 故事的所有阶段描述
	CallbackUrl   string      `json:"callback_url"`   // 回调地址
}

// GenerateSectionOutlinesResponse 生成卷纲/篇纲的响应
type GenerateSectionOutlinesResponse struct {
	StoryCharacterData map[string]interface{} `json:"story_character_data"` // 所有角色信息，不展示给用户
	WorldData          map[string]interface{} `json:"world_data"`           // 世界内部数据结构信息，不展示给用户
	EngineData         map[string]interface{} `json:"engine_data"`          // 推理引擎内部数据结构信息，不展示给用户
	SectionOutline     []interface{}          `json:"section_outline"`      // 所有卷纲（包含当前卷纲的角色卡信息）
}

// GenerateSectionOutlines 生成卷纲/篇纲
// 生成所有卷纲，每一个故事阶段对应多个卷纲
func (c *AIClient) GenerateSectionOutlines(req *GenerateSectionOutlinesRequest, ctx context.Context) (*GenerateSectionOutlinesResponse, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := &GenerateSectionOutlinesResponse{}
	err := c.sendRequest(http.MethodPost, "/deduce/init/generate_section_outlines", req, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (c *AIClient) GenerateChapterOutline(req map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := map[string]interface{}{}
	err := c.sendRequest(http.MethodPost, "/deduce/init/generate_chapter_outline", req, &resp, ctx)
	if err != nil {
		fmt.Println("GenerateChapterOutline error: ", err)
		return nil, err
	}

	return resp, nil
}

func (c *AIClient) GenerateChapterContent(req map[string]interface{}, ctx context.Context) (map[string]interface{}, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := map[string]interface{}{}
	err := c.sendRequest(http.MethodPost, "/deduce/init/generate_chapter_content", req, &resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
