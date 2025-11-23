package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HandleStepChapterBatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 批量生成正文(长篇)
func NewHandleStepChapterBatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HandleStepChapterBatchLogic {
	return &HandleStepChapterBatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HandleStepChapterBatchLogic) HandleStepChapterBatch(req *types.HandleStepChapterBatchReq) (resp *types.HandleStepChapterBatchResp, err error) {
	if req.Extra == nil {
		resp = &types.HandleStepChapterBatchResp{}
		return resp, errors.New("extra is nil")
	}

	timeInterval := req.Extra["time_interval"].(map[string]interface{})
	length := len(timeInterval["events"].([]interface{}))
	currentIndex := req.Extra["current_index"].(int)

	var event map[string]interface{}

	if length == req.Extra["event_index"].(int) {
		// 判断是否超过轮数 没有的话 调下一次预测事件
		event, err = l.StepNext(req)
		if err != nil {
			l.Error("Failed to get StepChapter response", logx.Field("error", err.Error()))
			return nil, err
		}
	} else {
		event, err = l.StepChapter(req)
		if err != nil {
			l.Error("Failed to get StepChapter response", logx.Field("error", err.Error()))
			return nil, err
		}

		maxChapters := 3
		if currentIndex+1 > maxChapters {
			// 章节数超过最大限制，结束生成
			ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
			defer cancel()

			err = l.svcCtx.BookModel.UpdateExtra(ctx, req.BookID, "{}", "text_generated")
			if err != nil {
				l.Error("Failed to update extra", logx.Field("error", err.Error()))
				return nil, err
			}

			return nil, nil
		}
	}

	reqJSON, err := json.Marshal(map[string]interface{}{
		"book_id": req.BookID,
		"Extra":   event,
	})

	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, err
	}

	err = l.createHTTPRequestStep(l.svcCtx.Config.ModelConf.FuncDeployUrl+fmt.Sprintf("/writer/book/%d/ai/main_text_batch_long", req.BookID), reqJSON)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, err
	}

	return nil, nil
}

func (l *HandleStepChapterBatchLogic) StepChapter(req *types.HandleStepChapterBatchReq) (event map[string]interface{}, err error) {
	chunk := req.Extra
	reqBody := chunk

	aiServiceURL := l.svcCtx.Config.ModelConf.LongBookModalUrl + "/deduce/infer/step_chapter"
	fmt.Println("aiServiceURL => ", aiServiceURL)

	if chunk["event"] != nil {
		reqBody["event"] = chunk["event"]
		reqBody["time_interval"] = chunk["time_interval"]
		reqBody["content_data"] = chunk["content_data"]
		reqBody["outline_data"] = chunk["outline_data"]
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, err
	}
	defer httpResp.Body.Close()
	fmt.Println(httpResp.StatusCode)
	if httpResp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
		}
		fmt.Println("body =>", string(body))
		var resp struct {
			Status             string                 `json:"status"`
			Message            string                 `json:"message"`
			Event              map[string]interface{} `json:"event"`
			TimeInterval       map[string]interface{} `json:"time_interval"`
			OutLineData        map[string]interface{} `json:"outline_data"`
			ContentData        map[string]interface{} `json:"content_data"`
			StoryCharacterData map[string]interface{} `json:"story_character_data"`
			EngineData         map[string]interface{} `json:"engine_data"`
			WorldData          map[string]interface{} `json:"world_data"`
			EventIndex         int                    `json:"event_index"`
		}
		err = json.Unmarshal(body, &resp)
		if err != nil {
			l.Error("Failed to unmarshal response body", logx.Field("error", err.Error()))
			return nil, err
		}

		fmt.Println("resp => ", resp)
		if resp.Status != "success" {
			l.Error("Failed to get StepChapter response", logx.Field("error", "status false"))
			return nil, err
		}

		eventMap := map[string]interface{}{
			"event":                resp.Event,
			"time_interval":        resp.TimeInterval,
			"outline_data":         resp.OutLineData,
			"content_data":         resp.ContentData,
			"story_character_data": resp.StoryCharacterData,
			"engine_data":          resp.EngineData,
			"world_data":           resp.WorldData,
			"event_index":          resp.EventIndex,
			"current_index":        reqBody["current_index"].(int) + 1,
		}

		err = l.SaveChapter(req.BookID, eventMap)

		if err != nil {
			l.Error("Failed to save chapter to database", logx.Field("error", err.Error()))
			return nil, err
		}

		return eventMap, nil
	} else {
		fmt.Println("Failed to get response:", httpResp.Status)
		return nil, err
	}
}

func (l *HandleStepChapterBatchLogic) StepNext(req *types.HandleStepChapterBatchReq) (event map[string]interface{}, err error) {
	chunk := req.Extra
	reqBody := chunk

	aiServiceURL := l.svcCtx.Config.ModelConf.LongBookModalUrl + "/deduce/infer/next_events_predict"
	fmt.Println("aiServiceURL => ", aiServiceURL)

	if chunk["event"] != nil {
		reqBody["event"] = chunk["event"]
		reqBody["time_interval"] = chunk["time_interval"]
		reqBody["content_data"] = chunk["content_data"]
		reqBody["outline_data"] = chunk["outline_data"]
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, err
	}
	defer httpResp.Body.Close()
	fmt.Println(httpResp.StatusCode)
	if httpResp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
		}
		fmt.Println("body =>", string(body))
		var resp struct {
			Status             string                 `json:"status"`
			Message            string                 `json:"message"`
			Event              map[string]interface{} `json:"event"`
			TimeInterval       map[string]interface{} `json:"time_interval"`
			OutLineData        map[string]interface{} `json:"outline_data"`
			ContentData        map[string]interface{} `json:"content_data"`
			StoryCharacterData map[string]interface{} `json:"story_character_data"`
			EngineData         map[string]interface{} `json:"engine_data"`
			WorldData          map[string]interface{} `json:"world_data"`
			EventIndex         int                    `json:"event_index"`
		}
		err = json.Unmarshal(body, &resp)
		if err != nil {
			l.Error("Failed to unmarshal response body", logx.Field("error", err.Error()))
			return nil, err
		}

		fmt.Println("resp => ", resp)
		if resp.Status != "success" {
			l.Error("Failed to get StepChapter response", logx.Field("error", "status false"))
			return nil, err
		}

		eventMap := map[string]interface{}{
			"event":                resp.Event,
			"time_interval":        resp.TimeInterval,
			"outline_data":         resp.OutLineData,
			"content_data":         resp.ContentData,
			"story_character_data": resp.StoryCharacterData,
			"engine_data":          resp.EngineData,
			"world_data":           resp.WorldData,
			"event_index":          resp.EventIndex,
			"current_index":        reqBody["current_index"].(int) + 1,
		}

		err = l.SaveChapter(req.BookID, eventMap)

		if err != nil {
			l.Error("Failed to save chapter to database", logx.Field("error", err.Error()))
			return nil, err
		}

		return eventMap, nil
	} else {
		fmt.Println("Failed to get response:", httpResp.Status)
		return nil, err
	}
}

func (l *HandleStepChapterBatchLogic) createHTTPRequestNext(url string, reqJSON []byte) error {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))

	httpReq, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	_, err = client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err
	}

	return nil
}

func (l *HandleStepChapterBatchLogic) createHTTPRequestStep(url string, reqJSON []byte) error {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))

	httpReq, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	_, err = client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err
	}

	return nil
}

func (l *HandleStepChapterBatchLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))

	httpReq, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

func (l *HandleStepChapterBatchLogic) SaveChapter(bookId int64, eventMap map[string]interface{}) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()
	event := eventMap["event"].(map[string]interface{})
	content_data := eventMap["content_data"].(map[string]interface{})
	content := content_data["content"].(string)
	runeContent := []rune(content)
	chapter := &model.Chapter{
		BookId: bookId,
		Title:  event["title"].(string),
		Content: sql.NullString{
			String: content_data["content"].(string),
			Valid:  true,
		},
		RichContent: sql.NullString{
			String: content_data["content"].(string),
			Valid:  true,
		},
		Position:  int64(eventMap["current_index"].(int)),
		WordCount: int64(len(runeContent)),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	// 保存到数据库
	_, err = l.svcCtx.ChapterModel.Insert(ctx, chapter)
	if err != nil {
		l.Error("Failed to save chapter to database", logx.Field("error", err.Error()))
		return err
	}
	return nil
}
