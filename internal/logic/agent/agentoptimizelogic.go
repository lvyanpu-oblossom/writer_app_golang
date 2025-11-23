package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
	"writer_service_golang/internal/svc"
)

type AgentOptimizeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAgentOptimizeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentOptimizeLogic {
	return &AgentOptimizeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentOptimizeLogic) AgentOptimize(req map[string]interface{}) (resp map[string]interface{}, err error) {
	aiResp := map[string]interface{}{}
	err = l.sendRequest(http.MethodPost, "/zhizhi/single_content_ai_refine", req, &aiResp, l.ctx)
	if err != nil {
		fmt.Println("zhizhi single_content_ai_refine", err.Error())
		return nil, err
	}

	return aiResp, nil
}

func (l *AgentOptimizeLogic) sendRequest(method, path string, reqBody, respBody interface{}, ctx context.Context) error {

	// 构建请求URL
	url := fmt.Sprintf("%s%s", l.svcCtx.Config.ModelConf.AiReoptimizeUrl, path)

	fmt.Println(fmt.Sprintf("sendRequest url => %s, req => %s ", url, util.JsonString(reqBody)))

	// 创建HTTP客户端
	httpClient := util.NewHttpClient(method, url)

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

	fmt.Println(fmt.Sprintf("sendResponse respBody => %s, respData => %s ", util.JsonString(respBody), string(respData)))

	return nil
}
