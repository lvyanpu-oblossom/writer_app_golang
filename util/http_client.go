package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"
)

type HttpClient struct {
	client      *http.Client      // 基础客户端
	url         string            // 请求地址
	method      string            // HTTP方法（GET/POST等）
	headers     map[string]string // 请求头
	queryParams url.Values        // URL查询参数
	jsonData    interface{}       // JSON数据体
	formData    url.Values        // 表单数据
	body        []byte            // 请求体
	proxy       string            // 代理地址
	timeout     time.Duration     // 超时时间
	retries     int               // 重试次数
}

// 初始化客户端（链式调用的起点）
func NewHttpClient(method, url string) *HttpClient {
	// 确保headers不为nil
	headers := make(map[string]string)
	
	// 创建一个新的http.Client而不是使用默认的
	client := &http.Client{
		Timeout: 30 * time.Minute,
	}
	
	return &HttpClient{
		client:  client,
		headers: headers,
		method:  method,
		url:     url,
		timeout: 30 * time.Minute,
		retries: 1,
	}
}

func (h *HttpClient) SetMethod(method string) *HttpClient {
	h.method = method
	return h
}

// 设置URL和HTTP方法
func (h *HttpClient) SetURL(url string) *HttpClient {
	h.url = url
	return h
}

// 添加请求头
func (h *HttpClient) SetHeader(key, value string) *HttpClient {
	h.headers[key] = value
	return h
}

// 添加URL查询参数
func (h *HttpClient) SetQueryParam(key, value string) *HttpClient {
	if h.queryParams == nil {
		h.queryParams = make(url.Values)
	}
	h.queryParams.Add(key, value)
	return h
}

// 批量添加URL查询参数
func (h *HttpClient) SetQueryParams(kvs map[string]string) *HttpClient {
	if h.queryParams == nil {
		h.queryParams = make(url.Values)
	}

	// 遍历map并逐个添加参数
	for key, value := range kvs {
		h.queryParams.Add(key, value)
	}
	return h
}

// 设置JSON请求体（自动添加Content-Type）
func (h *HttpClient) SetJSONBody(data interface{}) *HttpClient {
	h.jsonData = data
	h.headers["Content-Type"] = "application/json"
	return h
}

func (h *HttpClient) SetBody(data []byte) *HttpClient {
	h.body = data
	return h
}

// 设置表单数据（自动编码为x-www-form-urlencoded）
func (h *HttpClient) SetFormData(data map[string]string) *HttpClient {
	h.formData = url.Values{}
	for k, v := range data {
		h.formData.Add(k, v)
	}
	h.headers["Content-Type"] = "application/x-www-form-urlencoded"
	return h
}

// 设置代理
func (h *HttpClient) SetProxy(proxyURL string) *HttpClient {
	if proxyURL == "" {
		return h
	}
	proxy, err := url.Parse(proxyURL)
	if err != nil {
		fmt.Printf("Invalid proxy URL: %v\n", err)
		return h
	}
	h.client.Transport = &http.Transport{Proxy: http.ProxyURL(proxy)}
	return h
}

func (h *HttpClient) Send() ([]byte, int, error) {
	// 检查URL是否为空
	if h.url == "" {
		return nil, -1, fmt.Errorf("URL cannot be empty")
	}

	// 检查HTTP方法是否有效
	if h.method == "" {
		return nil, -1, fmt.Errorf("HTTP method cannot be empty")
	}

	// 确保client不为nil
	if h.client == nil {
		h.client = &http.Client{
			Timeout: 30 * time.Minute,
		}
	}

	var bodyBytes []byte
	var err error
	// 处理JSON或表单数据
	if h.jsonData != nil {
		bodyBytes, err = json.Marshal(h.jsonData)
		if err != nil {
			fmt.Println("JSON Marshal error: ", err)
			return nil, -1, err
		}
	} else if h.formData != nil {
		bodyBytes = []byte(h.formData.Encode())
	} else if h.body != nil {
		bodyBytes = h.body
	}

	// 发送请求（支持重试）
	var resp *http.Response
	var statusCode int = -1
	for i := 0; i <= h.retries; i++ {
		// 每次重试都重新创建请求体
		reqBody := bytes.NewReader(bodyBytes)
		// 构建请求对象
		req, err := http.NewRequest(h.method, h.url, reqBody)
		if err != nil {
			return nil, -1, err
		}

		// 添加查询参数
		if h.queryParams != nil {
			req.URL.RawQuery = h.queryParams.Encode()
		}

		// 设置请求头
		for k, v := range h.headers {
			req.Header.Set(k, v)
		}

		req.ContentLength = -1

		h.client.Timeout = h.timeout

		resp, err = h.client.Do(req)
		if err == nil {
			statusCode = resp.StatusCode
			if statusCode < 500 {
				break
			}
		}

		// 如果resp不为nil，关闭body以避免资源泄漏
		if resp != nil {
			resp.Body.Close()
			resp = nil
		}

		// 最后一次重试失败后不需要等待
		if i < h.retries {
			time.Sleep(time.Second * time.Duration(i+1))
		}
	}

	if err != nil {
		fmt.Printf("Final request failed: %v\n", err)
		return nil, statusCode, err
	}

	if resp == nil {
		return nil, statusCode, fmt.Errorf("no valid response received after %d retries", h.retries)
	}

	defer resp.Body.Close()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Failed to read response body: %v\n", err)
		return nil, statusCode, err
	}

	return respData, statusCode, nil
}

// 发送请求并返回校验器（用于链式校验）
func (h *HttpClient) SendAndValidate(t *testing.T) *ResponseValidator {
	respData, statusCode, err := h.Send()

	return NewValidator(t, statusCode, respData, err)
}
