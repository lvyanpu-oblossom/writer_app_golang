package zhizhiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"time"
	"writer_service_golang/util"
)

// ZhiZhiClient
type ZhiZhiClient struct {
	Config *Config // 客户端配置
}

// NewZhiZhiClient 创建一个新的AI客户端
func NewZhiZhiClient(baseURL string, token string) *ZhiZhiClient {
	return &ZhiZhiClient{
		Config: NewConfig(baseURL, token),
	}
}

// NewZhiZhiClientWithConfig 使用自定义配置创建一个新的AI客户端
func NewZhiZhiClientWithConfig(config *Config) *ZhiZhiClient {
	if config == nil {
		config = DefaultConfig()
	}
	return &ZhiZhiClient{
		Config: config,
	}
}

// buildQueryPath 构建带查询参数的请求路径
func buildQueryPath(path string, params interface{}) string {
	if params == nil {
		return path
	}

	query := make(url.Values)
	jsonData, _ := json.Marshal(params)
	var paramMap map[string]interface{}
	json.Unmarshal(jsonData, &paramMap)

	for k, v := range paramMap {
		if v != nil {
			switch val := v.(type) {
			case string:
				if val != "" {
					query.Add(k, val)
				}
			case float64:
				query.Add(k, fmt.Sprintf("%d", int64(val)))
			case int64:
				query.Add(k, fmt.Sprintf("%d", val))
			case int:
				query.Add(k, fmt.Sprintf("%d", val))
			}
		}
	}

	if len(query) > 0 {
		return fmt.Sprintf("%s?%s", path, query.Encode())
	}
	return path
}

// sendRequest 发送HTTP请求并解析响应
// method: HTTP方法（GET, POST等）
// path: API路径（不包含BaseURL）
// reqBody: 请求体（将被序列化为JSON）
// respBody: 响应体（将被反序列化，必须是指针类型）
func (c *ZhiZhiClient) sendRequest(method, path string, reqBody, respBody interface{}, ctx context.Context) error {
	// 处理 GET 请求的查询参数
	if method == http.MethodGet {
		path = buildQueryPath(path, reqBody)
		reqBody = nil // GET 请求不需要请求体
	}

	// 构建请求URL
	url := fmt.Sprintf("%s%s", c.Config.BaseURL, path)

	fmt.Printf("sendRequest method => %s, url => %s, req => %+v\n", method, url, reqBody)

	// 创建HTTP客户端
	httpClient := util.NewHttpClient(method, url)

	token := "Bearer " + c.Config.Token
	httpClient.SetHeader("Authorization", token)

	// 设置请求头
	httpClient.SetHeader("Accept", "application/json")

	if reqBody != nil {
		httpClient.SetJSONBody(reqBody)
	}

	// 发送请求
	respData, statusCode, err := httpClient.Send()

	if err != nil {
		return err
	}

	// 400为业务错误，跳过报错进行解析
	if statusCode != http.StatusOK && statusCode != http.StatusBadRequest {
		return fmt.Errorf("unexpected status code: %d, response: %s", statusCode, string(respData))
	}

	// 如果需要解析响应
	if respBody != nil && respData != nil {
		if err := json.Unmarshal(respData, respBody); err != nil {
			return errors.New("failed to unmarshal response")
		}
	}

	fmt.Println(fmt.Sprintf("sendResponse respBody => %s, respData => %s ", util.JsonString(respBody), string(respData)))

	return nil
}

type PublishStoriesReq struct {
	BookType          string    `json:"book_type"` // short / recreation
	OriginBookID      int64     `json:"origin_book_id"`
	Name              string    `json:"name"`
	Author            string    `json:"author"`
	AuthorID          string    `json:"author_id"`
	Chapters          []Chapter `json:"chapters"`
	Tags              []string  `json:"tags,omitempty"`
	Cover             string    `json:"cover,omitempty"`
	PublishChangeType string    `json:"publish_change_type,optional"` // 发布改动类型：typos 仅修正错别字/标点/语句不通，details 修改剧情细节，plot 调整人设/剧情走向，other 其他
	PublishChangeDesc string    `json:"publish_change_desc,optional"` // 发布改动说明
}

type Chapter struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type PublishStoriesRsp struct {
	Type string `json:"type"` // 错误类型，如 book_is_auditing, book_name_repeat
	Msg  string `json:"msg"`  // 错误信息
}

func (c *ZhiZhiClient) PublishStories(req *PublishStoriesReq, ctx context.Context) (*PublishStoriesRsp, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := &PublishStoriesRsp{}
	err := c.sendRequest(http.MethodPost, "/api/stories/publish", req, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

type StoryListReq struct {
	Name   string `json:"name,optional"`
	Status string `json:"status,optional"`  // 按状态查询，空表示查询所有状态
	Page   int64  `json:"page,default=1"`   // 页码，默认为1
	Limit  int64  `json:"limit,default=20"` // 每页数量，默认为20
}

type StoryListResp struct {
	Data StoryData `json:"data"` // 数据列表
}

type StoryData struct {
	Total int64       `json:"total"` // 总条数
	Data  []StoryItem `json:"data"`  // 数据列表
}

type StoryItem struct {
	Id           string                 `json:"id"`             // 作品ID
	Name         string                 `json:"name"`           // 作品名称
	Cover        string                 `json:"cover"`          // 封面图片链接
	Tags         []string               `json:"tags"`           // 标签
	Author       string                 `json:"author"`         // 作者
	AuthorId     string                 `json:"author_id"`      // 作者ID
	CreatedAt    int64                  `json:"created_at"`     // 创建时间
	UpdatedAt    int64                  `json:"updated_at"`     // 更新时间
	Status       int64                  `json:"status"`         // 状态，0:未审核 1:机审中 2机审失败 3:机审拒绝 4:机审成功 5:审核中 6:审核拒绝 7:审核通过 8:上架中 9:上架失败 10:上架成功
	Comments     string                 `json:"comments"`       // 审核备注
	BookType     string                 `json:"book_type"`      // 书籍类型
	OriginBookId int64                  `json:"origin_book_id"` // 原书籍ID
	Source       int8                   `json:"source"`         // 来源
	Extra        map[string]interface{} `json:"extra"`          // 额外信息
	WordsCount   int64                  `json:"words_count"`    // 字数
	ChapterCount int64                  `json:"chapter_count"`  // 总章数
}

func (c *ZhiZhiClient) StoryPublishList(req *StoryListReq, ctx context.Context) (*StoryListResp, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := &StoryListResp{}
	err := c.sendRequest(http.MethodGet, "/api/stories/publish", req, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

type StoryDetailReq struct {
	Id string `json:"id"` // 作品ID
}

type StoryDetailResp struct {
	Data StoryDetail `json:"data"` // 数据列表
}

type StoryDetail struct {
	Id        string                   `json:"id"`         // 作品ID
	Name      string                   `json:"name"`       // 作品名称
	Cover     string                   `json:"cover"`      // 封面图片链接
	Chapters  []map[string]interface{} `json:"chapters"`   // 作品内容
	Tags      []string                 `json:"tags"`       // 标签
	Author    string                   `json:"author"`     // 作者
	AuthorId  string                   `json:"author_id"`  // 作者ID
	CreatedAt int64                    `json:"created_at"` // 创建时间
	UpdatedAt int64                    `json:"updated_at"` // 更新时间
}

func (c *ZhiZhiClient) StoryDetail(req *StoryDetailReq, ctx context.Context) (*StoryDetailResp, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := &StoryDetailResp{}
	err := c.sendRequest(http.MethodGet, fmt.Sprintf("/api/stories/%s", req.Id), nil, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

type ZhizhiUploadResp struct {
	Data ZhizhiUploadData `json:"data"`
}

type ZhizhiUploadData struct {
	Url string `json:"url"`
}

// UploadFile 上传文件（包含文件数据）
func (c *ZhiZhiClient) UploadFile(fileHeader *multipart.FileHeader, fileKey, fileType string, ctx context.Context) (*ZhizhiUploadResp, error) {
	if fileHeader == nil {
		return nil, errors.New("file cannot be nil")
	}

	// 构建请求URL
	url := fmt.Sprintf("%s%s", c.Config.BaseURL, "/upload_simple/file")

	// 创建multipart请求
	req, err := util.CreateMultipartUploadRequest(url, map[string]string{
		"file_key":  fileKey,
		"file_type": fileType,
	}, map[string]*multipart.FileHeader{
		"file": fileHeader,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create multipart request: %v", err)
	}

	// 设置认证头
	token := "Bearer " + c.Config.Token
	req.Header.Set("Authorization", token)

	// 发送请求
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, response: %s", resp.StatusCode, string(respData))
	}

	// 解析响应
	result := &ZhizhiUploadResp{}
	if err := json.Unmarshal(respData, result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %v", err)
	}

	fmt.Println(fmt.Sprintf("sendResponse respBody => %s, respData => %s ", util.JsonString(result), string(respData)))

	return result, nil
}

type AgentPublishReq struct {
	Id       int                    `json:"id"`        // ID
	AuthorId string                 `json:"author_id"` // 用户ID
	Name     string                 `json:"name"`      // 名称
	Type     string                 `json:"type"`      // 类型：original 原创；fanfic 同人；unoriginal 非原创
	Sex      string                 `json:"sex"`       // 性别：man/female
	Extra    map[string]interface{} `json:"extra"`     // json数据
}

type AgentPublishResp struct {
	Id int `json:"id"` // ID
}

func (c *ZhiZhiClient) AgentPublish(req *AgentPublishReq, ctx context.Context) (*AgentPublishResp, error) {
	if req == nil {
		return nil, errors.New("request cannot be nil")
	}

	resp := &AgentPublishResp{}
	err := c.sendRequest(http.MethodPost, fmt.Sprintf("/api/agent/%d/publish", req.Id), req, resp, ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}
