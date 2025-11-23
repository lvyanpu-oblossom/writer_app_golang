package appbase_client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/util"
)

// AppbaseClient
type AppbaseClient struct {
	Config *Config // 客户端配置
}

// AppbaseClient 创建一个新的AI客户端
func NewAppbaseClient(baseURL string) *AppbaseClient {
	return &AppbaseClient{
		Config: NewConfig(baseURL),
	}
}

// NewAIClientWithConfig 使用自定义配置创建一个新的AI客户端
func NewAppbaseClientWithConfig(config *Config) *AppbaseClient {
	if config == nil {
		config = DefaultConfig()
	}
	return &AppbaseClient{
		Config: config,
	}
}

// sendRequest 发送HTTP请求并解析响应
// method: HTTP方法（GET, POST等）
// path: API路径（不包含BaseURL）
// reqBody: 请求体（将被序列化为JSON）
// respBody: 响应体（将被反序列化，必须是指针类型）
func (c *AppbaseClient) sendRequest(method, path string, token string, reqBody, respBody interface{}) error {
	// 构建请求URL
	url := fmt.Sprintf("%s%s", c.Config.BaseURL, path)

	fmt.Println(fmt.Sprintf("sendRequest url => %s, req => %s ", url, util.JsonString(reqBody)))

	// 创建HTTP客户端
	httpClient := util.NewHttpClient(method, url)

	// 设置请求头
	httpClient.SetHeader("Accept", "application/json")

	if token != "" {
		httpClient.SetHeader("Authorization", token)
	}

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

func (c *AppbaseClient) CalcWordCountConsume(ctx context.Context, req map[string]interface{}) error {
	token := middleware.GetToken(ctx)
	if token == "" {
		return errors.New("token is empty")
	}

	token = "Bearer " + token

	fmt.Println("token => ", token)

	err := c.sendRequest(http.MethodPost, "/asset/consume", token, req, nil)
	return err
}

type AssetBalanceResponse struct {
	Quantity int   `json:"quantity"` // 字数余额
	Expired  int64 `json:"expired"`  // 到期时间
}

func (c *AppbaseClient) ValidateUserAsset(ctx context.Context) (bool, error) {
	asset, err := c.AssetBalance(ctx)
	if err != nil {
		fmt.Println("ValidateUserAsset error => ", err)
		return false, err
	}
	nowTime := time.Now()
	if nowTime.UnixMilli() < asset.Expired {
		return true, nil
	}
	if asset.Quantity > 100 {
		return true, nil
	}

	return false, nil
}

func (c *AppbaseClient) AssetBalance(ctx context.Context) (*AssetBalanceResponse, error) {
	token := middleware.GetToken(ctx)
	if token == "" {
		return nil, errors.New("token is empty")
	}

	token = "Bearer " + token
	resp := &AssetBalanceResponse{}
	err := c.sendRequest(http.MethodGet, "/asset/balance", token, nil, resp)
	return resp, err
}
