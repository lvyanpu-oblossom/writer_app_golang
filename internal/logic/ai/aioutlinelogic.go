package ai

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/lib/ai_client"
	"writer_service_golang/internal/middleware"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type AiOutLineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

func NewAiOutLineLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *AiOutLineLogic {
	return &AiOutLineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}

// type AiOutLineLong struct {
// 	Outline          string `json:"outline"`
// 	SimpleBackground string `json:"simple_background"`
// }

func (l *AiOutLineLogic) AiOutLine(req *types.OutlineReq) (resp *types.AiContentResp, err error) {
	assetValid, err := l.svcCtx.AppbaseClient.ValidateUserAsset(l.ctx)
	if err != nil {
		return nil, err
	}
	if !assetValid {
		return nil, config.ErrorWordcountNotEnough
	}

	bookID := req.BookID

	if req.BookType == "short" {
		if req.Extra != nil && req.Extra["stream"] != nil && !req.Extra["stream"].(bool) {
			content, err := l.makeAIRequest(req, bookID)
			if err != nil {
				return nil, err
			}
			return &types.AiContentResp{
				Content: content,
			}, nil
		}

		return l.handleStreamingResponse(req, bookID)
	} else if req.BookType == "long" {
		userID := middleware.GetUserID(l.ctx)
		if userID == "" {
			return nil, fmt.Errorf("userID is empty")
		}

		book, err := model.GetLongBookExtra(l.svcCtx.DB, l.ctx, userID, req.BookID)
		if err != nil {
			fmt.Println("GetLongBookExtra error: ", err)
			return nil, err
		}

		// 调用ai接口生成卷纲
		aiReq := &ai_client.GenerateSectionOutlinesRequest{
			WorldSetting:  req.Extra["world_setting"],
			StorySections: req.Extra["story_sections"],
			CallbackUrl:   fmt.Sprintf("%s/writer/book/%d/ai/outline/callback", l.svcCtx.Config.WriterService.URL, bookID),
		}
		util.PrintJson(aiReq)
		_, err = l.svcCtx.AiClient.GenerateSectionOutlines(aiReq, l.ctx)
		if err != nil {
			fmt.Println("GenerateSectionOutlines error: ", err)
			return nil, err
		}

		extra := map[string]interface{}{}

		if book.Extra.Valid {
			err = json.Unmarshal([]byte(book.Extra.String), &extra)
			if err != nil {
				return nil, err
			}
		}

		sqlExtra := map[string]interface{}{}

		if req.Extra != nil {
			sqlExtra["inspiration"] = extra["inspiration"]
			sqlExtra["world_setting"] = req.Extra["world_setting"]
			sqlExtra["story_sections"] = req.Extra["story_sections"]
		}

		extraStr, err := json.Marshal(sqlExtra)
		if err != nil {
			fmt.Println("json.Marshal error: ", err)
			return nil, err
		}

		err = model.UpdateExtraAndStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, string(extraStr), "outline_generating")
		if err != nil {
			return nil, err
		}
	}

	// else {
	// 	err := l.makeAIRequest(req, bookID)
	// 	if err != nil {
	// 		l.Error("Failed to make AI request", logx.Field("error", err.Error()))
	// 		return nil, err
	// 	}
	// }

	return &types.AiContentResp{}, nil
}

func (l *AiOutLineLogic) handleStreamingResponse(req *types.OutlineReq, bookID int64) (*types.AiContentResp, error) {
	// 打点逻辑
	recordReq, err := l.prepareRequestBody(req)
	if err != nil {
		return nil, err
	}

	userId := middleware.GetUserID(l.ctx)

	if userId == "" {
		return nil, fmt.Errorf("userID is empty")
	}

	if req.Extra["perspective"] != nil {
		perspectiveStr, err := json.Marshal(map[string]interface{}{
			"perspective": req.Extra["perspective"],
		})

		if err != nil {
			fmt.Println("json.Marshal error: ", err)
			return nil, err
		}

		err = model.UpdateLongBookFields(l.svcCtx.DB, l.ctx, &model.LongBookFields{
			BookId: bookID,
			UserId: userId,
			Extra:  string(perspectiveStr),
		})

		if err != nil {
			fmt.Println("UpdateLongBookFields error: ", err)
			return nil, err
		}
	}

	recordReq["type"] = req.BookType

	if req.PreGenerateId != 0 {
		recordReq["pre_generate_id"] = req.PreGenerateId
	}

	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/gen_outlines", l.svcCtx.Config.ModelConf.ModelUrl)

	// Create the request body
	reqBody, err := l.prepareRequestBody(req)
	if err != nil {
		return nil, err
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	fmt.Println("aiServiceURL: => ", aiServiceURL)

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		fmt.Println("Failed to create HTTP request", err.Error())
		return nil, err
	}

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	// Process the streaming response
	scanner := bufio.NewScanner(httpResp.Body)

	// Use a buffer to accumulate the full content for history
	var fullContent strings.Builder

	// Stream response back to client
	flusher, ok := l.w.(http.Flusher)
	if !ok {
		fmt.Println("Streaming not supported")
		l.Error("Streaming not supported")
		return nil, fmt.Errorf("streaming not supported")
	}

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimPrefix(line, "data:")
		fmt.Println("line: => ", line)
		if len(line) == 0 {
			continue
		}

		// Parse the line as JSON
		var chunk struct {
			ModelName string `json:"model"`
			Choices   []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Created int64                  `json:"created"`
			Usage   map[string]interface{} `json:"usage"`
		}

		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			l.Error("Failed to parse chunk", logx.Field("error", err.Error()), logx.Field("line", line))
			continue
		}

		if chunk.Usage != nil {
			if chunk.Usage["prompt_tokens"] != nil {
				if promptTokens, ok := chunk.Usage["prompt_tokens"].(float64); ok {
					// 将 float64 转换为 int64
					recordReq["prompt_tokens"] = int64(promptTokens)
				}
			} else {
				recordReq["prompt_tokens"] = int64(0)
			}
			if chunk.Usage["completion_tokens"] != nil {
				if completionTokens, ok := chunk.Usage["completion_tokens"].(float64); ok {
					recordReq["completion_tokens"] = int64(completionTokens)
				}
			} else {
				recordReq["completion_tokens"] = int64(0)
			}
			if chunk.Usage["completion_tokens_details"] != nil {
				// 尝试将 completion_tokens_details 转换为 map[string]interface{} 类型
				if details, ok := chunk.Usage["completion_tokens_details"].(map[string]interface{}); ok {
					if details["reasoning_tokens"] != nil {
						if reasoningTokens, ok := details["reasoning_tokens"].(float64); ok {
							// 将 float64 转换为 int64
							recordReq["reasoning_tokens"] = int64(reasoningTokens)
						}
					} else {
						recordReq["reasoning_tokens"] = int64(0)
					}
				} else {
					recordReq["reasoning_tokens"] = int64(0)
				}
			} else {
				recordReq["reasoning_tokens"] = int64(0)
			}

			fmt.Println("recordReq[reasoning_tokens] => ", recordReq["reasoning_tokens"])
			if chunk.ModelName != "" {
				recordReq["model_name"] = chunk.ModelName
			}
			if chunk.Created != 0 {
				recordReq["latency"] = util.CalcTime(chunk.Created)
			}

			modelName := ""
			if chunk.ModelName != "" {
				modelName = chunk.ModelName
			}
			aiContentId := l.saveToHistory(bookID, modelName, fullContent.String(), "", recordReq)
			if aiContentId == 0 {
				fmt.Println("Failed to save to history")
				break
			}
			jsonResp := fmt.Sprintf("{\"content\":\"\", \"id\":%d }", aiContentId)
			fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
			flusher.Flush()
			break
		}

		if chunk.Choices == nil || len(chunk.Choices) == 0 {
			continue
		}

		// Append to the full content
		fullContent.WriteString(chunk.Choices[0].Delta.Content)

		fixMsg := strings.ReplaceAll(chunk.Choices[0].Delta.Content, "\"", "\\\"")
		fixMsg = strings.ReplaceAll(fixMsg, "\n", "\\n")

		// Stream the chunk to the client
		jsonResp := fmt.Sprintf("{\"content\":\"%s\"}", fixMsg)
		fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
		flusher.Flush()
	}

	if err := scanner.Err(); err != nil {
		l.Error("Error reading stream", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("error reading stream: %w", err)
	}

	// Return an empty response since we've already written directly to the response writer
	return &types.AiContentResp{}, nil
}

func (l *AiOutLineLogic) prepareRequestBody(req *types.OutlineReq) (map[string]interface{}, error) {
	// Create the base request body
	extra := req.Extra
	reqBody := map[string]interface{}{
		"tags":          req.Tags,
		"custom_demand": req.CustomDemand,
		"hook":          "",
	}

	if extra["perspective"] != nil {
		reqBody["perspective"] = extra["perspective"]
	}

	return reqBody, nil
}

func (l *AiOutLineLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

func (l *AiOutLineLogic) saveToHistory(bookID int64, modelName, content string, extra string, req map[string]interface{}) int64 {
	aiContentId := int64(0)
	if content == "" {
		return aiContentId
	}

	// Create response JSON for history
	responseData := map[string]interface{}{
		"model_name": modelName,
		"content":    content,
	}
	responseJSON, err := json.Marshal(responseData)
	if err != nil {
		l.Error("Failed to marshal history data", logx.Field("error", err.Error()))
		return aiContentId
	}

	// Create AI content record
	aiContent := &model.AiContent{
		BookId:   bookID,
		Type:     "outline",
		Response: responseJSON,
		Extra: sql.NullString{
			String: extra,
			Valid:  true,
		},
	}

	if req != nil {
		aiContent.Request = sql.NullString{
			String: util.MapToJSON(req),
			Valid:  true,
		}

		aiContent.ModelName = req["model_name"].(string)
		aiContent.Latency = req["latency"].(float64)
		aiContent.PromptTokens = req["prompt_tokens"].(int64)
		aiContent.CompletionTokens = req["completion_tokens"].(int64)
		aiContent.ReasoningTokens = req["reasoning_tokens"].(int64)

		if req["pre_generate_id"] != nil {
			aiContent.PreGenerateId = req["pre_generate_id"].(int64)
			err = model.UpdateAIContent(l.ctx, l.svcCtx.DB, aiContent.PreGenerateId, map[string]interface{}{
				"regenerated": true,
			})
			if err != nil {
				l.Error("Failed to update extra", logx.Field("error", err.Error()))
				return aiContentId
			}
		}
	}

	// Insert into database (ignore error as it's not critical)
	result, err := l.svcCtx.AiContentModel.Insert(l.ctx, aiContent)
	if err != nil {
		l.Error("Failed to save to history", logx.Field("error", err.Error()))
		return aiContentId
	}

	contentId, err := result.LastInsertId()
	if err != nil {
		l.Error("Failed to get contentId", logx.Field("error", err.Error()))
		return aiContentId
	}

	if util.IsConsumeAsset(req["type"].(string)) {
		err = l.svcCtx.AppbaseClient.CalcWordCountConsume(l.ctx, map[string]interface{}{
			"quantity": len([]rune(content)),
			"extra": map[string]interface{}{
				"id":        contentId,
				"book_type": req["type"].(string),
				"ai_type":   "outline",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return aiContentId
		}
	}

	return contentId
}

func (l *AiOutLineLogic) makeAIRequest(req *types.OutlineReq, bookId int64) (string, error) {
	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/gen_outlines", l.svcCtx.Config.ModelConf.ModelUrl)

	fmt.Println(aiServiceURL)

	// Create the request body
	reqBody, err := l.prepareRequestBody(req)
	if err != nil {
		return "", err
	}

	reqBody["stream"] = "false"

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	fmt.Println("reqJSON: => ", string(reqJSON))
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return "", err
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return "", err
	}
	defer httpResp.Body.Close()

	// Read and parse the response
	return l.parseAIResponse(bookId, httpResp, req)
}

func (l *AiOutLineLogic) parseAIResponse(bookId int64, resp *http.Response, req *types.OutlineReq) (string, error) {
	if resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(resp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return "", err
		}

		fmt.Println("resp.Body => ", string(body))

		var chunk struct {
			Content string `json:"content"`
		}

		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return "", err
		}

		return chunk.Content, nil
	}
	return "", fmt.Errorf("AI service returned an error: %s", resp.Status)
}
