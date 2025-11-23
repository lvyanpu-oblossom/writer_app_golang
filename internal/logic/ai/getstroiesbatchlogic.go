package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetStroiesBatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetStroiesBatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetStroiesBatchLogic {
	return &GetStroiesBatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetStroiesBatchLogic) GetStroiesBatch(req *types.GetStroiesBatchReq) (resp *types.GetStroiesBatchResp, err error) {
	// todo: add your logic here and delete this line
	l.HandleUploadMaterials(req.Stories, req.BookID)
	return &types.GetStroiesBatchResp{
		Success: true,
	}, nil
}

func (l *GetStroiesBatchLogic) HandleUploadMaterials(stories []map[string]interface{}, bookId int64) {
	book, err := l.svcCtx.BookModel.FindOneNoUser(bookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("HandleUploadMaterials FindOne error: %v", err)
		return
	}

	var extra map[string]interface{}

	if book.Extra.Valid && book.Extra.String != "" {
		err = json.Unmarshal([]byte(book.Extra.String), &extra)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("Unmarshal error: %v", err)
			return
		}

		if stories == nil || len(stories) == 0 {
			l.handleError(bookId, extra)
			l.Error("Failed to update extra", logx.Field("error", err.Error()))
			return
		}

		err = l.svcCtx.BookModel.UpdateExtra(l.ctx, bookId, book.Extra.String, "resource_analysing")
		if err != nil {
			l.Error("Failed to update extra", logx.Field("error", err.Error()))
			return
		}
	}

	var name string
	if extra["name"] != nil {
		name = extra["name"].(string)
	}

	for _, story := range stories {
		story = story["story"].(map[string]interface{})
		fmt.Println("GetProtagonistSetting => ", story)
		// 2. 每个章节story，调取模型端主人公角色的接口，获取每章节的主人公信息。
		var protagonistSetting ProtagonistSetting
		protagonistSetting, err = l.GetProtagonistSetting(story, name)
		if err != nil {
			l.Error("Failed to get protagonist setting", logx.Field("error", err.Error()))
			l.handleError(bookId, extra)
			break
		}

		story["protagonist"] = name
		metadata := story["metadata"].(map[string]interface{})
		metadata["protagonist_information"] = protagonistSetting

		actions := story["development"].(map[string]interface{})

		tempActions := []map[string]interface{}{}
		fmt.Println(actions["actions"])
		for _, action := range actions["actions"].([]interface{}) {
			actionMap, ok := action.(map[string]interface{})
			if !ok {
				l.handleError(bookId, extra)
				l.Error("action is not a map[string]interface{}", logx.Field("action", action))
				continue
			}
			tempActions = append(tempActions, map[string]interface{}{
				"subjective_time":   actionMap["zg_time"],
				"objective_time":    actionMap["kg_time"],
				"event_description": actionMap["action"],
			})
		}

		story["actions"] = tempActions
	}

	if err != nil {
		return
	}

	// 3.根据客户端上传的文风，调取模型端文风特征提取接口 获取相应的文风
	styleTag := ""
	styleText := ""
	style := ""
	if extra["writing_style"] != nil {
		styleTag = extra["writing_style"].(string)
	}
	if extra["imitate_writing_style"] != nil {
		styleText = extra["imitate_writing_style"].(string)
	}
	if styleTag != "" || styleText != "" {
		err, style = l.GetStyle(styleText, styleTag)
		if err != nil {
			l.handleError(bookId, extra)
			l.Error("Failed to get style", logx.Field("error", err.Error()))
			return
		}
	}

	storyInfos := map[string]interface{}{
		"style":   style,
		"stories": stories,
	}

	tempStr, err := json.Marshal(storyInfos)
	if err != nil {
		l.handleError(bookId, extra)
		l.Error("Failed to marshal temp", logx.Field("error", err.Error()))
		return
	}

	err = l.svcCtx.BookModel.UpdateExtra(l.ctx, bookId, string(tempStr), "chapter_editing")
	if err != nil {
		l.handleError(bookId, extra)
		l.Error("Failed to update extra", logx.Field("error", err.Error()))
		return
	}
}

func (l *GetStroiesBatchLogic) handleError(bookId int64, extra map[string]interface{}) {
	extraStr, err := json.Marshal(extra)
	if err != nil {
		l.Error("Failed to marshal extra", logx.Field("error", err.Error()))
		return
	}
	err = l.svcCtx.BookModel.UpdateExtra(l.ctx, bookId, string(extraStr), "resource_analysis_failed")
	if err != nil {
		l.Error("Failed to update extra", logx.Field("error", err.Error()))
		return
	}
}

// 根据素材获取故事
func (l *GetStroiesBatchLogic) GetStories(extra map[string]interface{}) (error, []map[string]interface{}) {
	aiServiceURL := l.svcCtx.Config.ModelConf.StoriesModelUrl + "/get/stories"
	fmt.Println("aiServiceURL => ", aiServiceURL)
	// Create the request body
	reqBody := map[string]interface{}{
		"text_list": extra["source_contents"],
		"direct":    false, //仅返回测试示例
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Println("Failed to marshal request body")
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return err, nil
	}

	fmt.Println("reqJSON => ")

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		fmt.Println("Failed to create HTTP request")
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err, nil
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{
		//Timeout: 300 * time.Second,
	}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		fmt.Println("Failed to send request to AI service")
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err, nil
	}
	defer httpResp.Body.Close()
	fmt.Println("httpResp.StatusCode => ", httpResp.StatusCode)
	if httpResp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		fmt.Println("body => ", string(body))
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return err, nil
		}
		var chunk struct {
			Stories []map[string]interface{} `json:"stories"`
		}
		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		fmt.Println(777777, chunk.Stories)
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return err, nil
		}

		return nil, chunk.Stories
	} else {
		fmt.Println("Failed to get response:", httpResp.Status)
		return errors.New("httpResp.StatusCode"), nil
	}
}

func (l *GetStroiesBatchLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))

	httpReq, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		fmt.Println("Failed to create HTTP request", err)
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

// 获取文风特征
func (l *GetStroiesBatchLogic) GetStyle(text string, tag string) (error, string) {
	aiServiceURL := l.svcCtx.Config.ModelConf.ModelUrl + "/rewrite/style_analyze"
	fmt.Println("aiServiceURL => ", aiServiceURL)
	reqBody := map[string]string{
		"text": text,
		"tag":  tag,
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return err, ""
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err, ""
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err, ""
	}
	defer httpResp.Body.Close()
	fmt.Println(httpResp.StatusCode)
	if httpResp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return err, ""
		}
		var chunk struct {
			RewriteStyle string `json:"rewrite_style"`
		}
		err = json.Unmarshal(body, &chunk)
		if err != nil {
			l.Error("Failed to unmarshal response body", logx.Field("error", err.Error()))
			return err, ""
		}
		return nil, chunk.RewriteStyle
	} else {
		fmt.Println("Failed to get response:", httpResp.Status)
		return errors.New("httpResp.StatusCode"), ""
	}
}

// 获取主人公角色
func (l *GetStroiesBatchLogic) GetProtagonistSetting(story map[string]interface{}, name string) (ProtagonistSetting, error) {
	aiServiceURL := l.svcCtx.Config.ModelConf.ModelUrl + "/api/character"
	fmt.Println("aiServiceURL => ", aiServiceURL)
	reqBody := map[string]interface{}{
		"story": story,
		"name":  name,
	}

	respBody, code, err := util.HttpPostJsonObject(aiServiceURL, reqBody)
	if err != nil {
		fmt.Println(err)
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return ProtagonistSetting{}, err
	}

	if code != http.StatusOK {
		fmt.Println(code)
		return ProtagonistSetting{}, fmt.Errorf("failed to get response from AI service: %d", code)
	}

	var chunk ProtagonistSettingResponse
	err = json.Unmarshal(respBody, &chunk)
	if err != nil {
		l.Error("Failed to unmarshal response body", logx.Field("error", err.Error()))
		return ProtagonistSetting{}, err
	}

	return chunk.ProtagonistSetting, nil
}

// 主人公角色设置
type ProtagonistSetting struct {
	Name                   string `json:"name"`
	PersonalInformation    string `json:"personal_information"`
	InnerWorld             string `json:"inner_world"`
	CharacterRelationships string `json:"character_relationships"`
}

// 返回的主人公角色设置
type ProtagonistSettingResponse struct {
	ProtagonistSetting ProtagonistSetting `json:"protagonist_setting"`
}
