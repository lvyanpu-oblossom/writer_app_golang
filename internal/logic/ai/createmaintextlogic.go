package ai

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateMaintextLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

func NewCreateMaintextLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *CreateMaintextLogic {
	return &CreateMaintextLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}
func (l *CreateMaintextLogic) CreateMaintext(req *types.CreateMaintextReq) (resp *types.AiContentResp, err error) {
	if req.BookType == "long" || req.BookType == "short" {
		assetValid, err := l.svcCtx.AppbaseClient.ValidateUserAsset(l.ctx)
		if err != nil {
			return nil, err
		}
		if !assetValid {
			return nil, config.ErrorWordcountNotEnough
		}
	}

	bookID := req.BookID
	userID := middleware.GetUserID(l.ctx)

	bookInfo, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookID)
	if err != nil {
		l.Error("Failed to get book info", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to get book info: %w", err)
	}
	if bookInfo == nil {
		return nil, config.ErrorBookNotFound
	}

	hasEdited := false

	if bookInfo.ChapterOut.Valid {
		chapterOutlines := []types.ChapterItem{}
		err = json.Unmarshal([]byte(bookInfo.ChapterOut.String), &chapterOutlines)
		if err != nil {
			l.Error("Failed to unmarshal chapter outline", logx.Field("error", err.Error()))
			return nil, fmt.Errorf("failed to unmarshal chapter outline: %w", err)
		}

		fmt.Println("chapterOutlines: => ", chapterOutlines)
		fmt.Println("req.Chapter: => ", req.Chapter)

		if len(chapterOutlines) != len(req.Chapter) {
			hasEdited = true
		} else {
			for i, chapter := range req.Chapter {
				if chapter.Title != chapterOutlines[i].Title || chapter.Summary != chapterOutlines[i].Summary || chapter.Number != chapterOutlines[i].Number {
					hasEdited = true
					break
				}
			}
		}

		fmt.Println("hasEdited: => ", hasEdited)
	}

	err = l.saveChapterOutline(bookID, req.Chapter)
	if err != nil {
		l.Error("Failed to save chapter outline", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to save chapter outline: %w", err)
	}

	// Check if streaming is requested
	return l.handleStreamingResponse(req, bookID, bookInfo, hasEdited)
}

func (l *CreateMaintextLogic) saveChapterOutline(bookID int64, chapterOutlines []types.ChapterItem) error {
	chapterOutlineJson, err := json.Marshal(chapterOutlines)
	if err != nil {
		return err
	}
	err = l.svcCtx.BookModel.UpdateChapterOutline(l.ctx, bookID, string(chapterOutlineJson))
	if err != nil {
		l.Error("Failed to save chapter outline", logx.Field("error", err.Error()))
		return err
	}
	return nil
}

func (l *CreateMaintextLogic) handleStreamingResponse(req *types.CreateMaintextReq, bookID int64, bookInfo *model.Book, hasEdited bool) (*types.AiContentResp, error) {
	// 打点逻辑
	recordReq, err := l.prepareRequestBody(req, bookInfo)
	if err != nil {
		return nil, err
	}
	recordReq["type"] = req.BookType
	if req.PreGenerateId != 0 {
		recordReq["pre_generate_id"] = req.PreGenerateId
	}
	if req.ParentInputId != 0 {
		recordReq["parent_input_id"] = req.ParentInputId
	}
	if hasEdited {
		recordReq["edited"] = true
	}

	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/gen_content", l.svcCtx.Config.ModelConf.ModelUrl)

	// Create the request body
	reqBody, err := l.prepareRequestBody(req, bookInfo)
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
			aiContentId := l.saveToHistory(bookID, modelName, fullContent.String(), recordReq)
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

func (l *CreateMaintextLogic) prepareRequestBody(req *types.CreateMaintextReq, bookInfo *model.Book) (map[string]interface{}, error) {
	// Create the base request body

	type outlineItem struct {
		Background string `json:"Background"`
	}

	outlineItemBg := outlineItem{
		Background: "",
	}

	if req.Outline != "" {
		outlineItemBg.Background = req.Outline
	} else {
		if bookInfo.Outline.Valid {
			outlineItemBg.Background = bookInfo.Outline.String
		} else {
			return nil, fmt.Errorf("failed to prepare request: Outline")
		}
	}

	var profiles []model.PersonalProfile

	if len(req.Character_Settings) > 0 {
		for _, profile := range req.Character_Settings {
			profiles = append(profiles, model.PersonalProfile{
				Number:        profile.Number,
				Name:          profile.Name,
				Personality:   profile.Personality,
				LanguageStyle: profile.LanguageStyle,
			})
		}
	} else {
		if bookInfo.Profile.Valid {
			if err := json.Unmarshal([]byte(bookInfo.Profile.String), &profiles); err != nil {
				l.Error("Failed to unmarshal profile", logx.Field("error", err.Error()))
				return nil, fmt.Errorf("failed to prepare request: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to prepare request: bookInfo.Profile")
		}
	}

	reqBody := map[string]interface{}{
		"outline":            outlineItemBg,
		"chapter":            req.Chapter,
		"Character_Settings": profiles,
		"text_prev":          req.TextPrev,
		"write_demand":       req.WriteDemand,
		"Number":             strconv.FormatInt(req.Number, 10),
	}

	if bookInfo.Extra.Valid {
		var extra map[string]interface{}
		if err := json.Unmarshal([]byte(bookInfo.Extra.String), &extra); err != nil {
			l.Error("Failed to unmarshal extra", logx.Field("error", err.Error()))
			return nil, fmt.Errorf("failed to prepare request: %w", err)
		}

		if extra["perspective"] != nil {
			reqBody["perspective"] = extra["perspective"]
		}
	}

	return reqBody, nil
}

func (l *CreateMaintextLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

func (l *CreateMaintextLogic) saveToHistory(bookID int64, modelName, content string, req map[string]interface{}) int64 {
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
		Type:     "main_text",
		Response: responseJSON,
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
		if req["parent_input_id"] != nil {
			if req["edited"] == true {
				err = model.UpdateAIContent(l.ctx, l.svcCtx.DB, req["parent_input_id"].(int64), map[string]interface{}{
					"edited": true,
				})
				if err != nil {
					l.Error("Failed to update extra", logx.Field("error", err.Error()))
					return aiContentId
				}
			}
			aiContent.ParentInputId = req["parent_input_id"].(int64)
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
				"ai_type":   "main_text",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return aiContentId
		}
	}

	return contentId
}

func (l *CreateMaintextLogic) prepareRequestBodyLong(req *types.CreateMaintextReq) (map[string]interface{}, error) {
	// Create the base request body

	reqBody := map[string]interface{}{
		"debug":    false,
		"ext_body": req.ExtBody,
		"Number":   req.Number,
	}

	return reqBody, nil
}

func (l *CreateMaintextLogic) makeAIRequest(req *types.CreateMaintextReq, bookId int64) error {
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/generate/content", l.svcCtx.Config.ModelConf.LongBookModalUrl)

	fmt.Println(99998, aiServiceURL)

	// Create the request body
	reqBody, err := l.prepareRequestBodyLong(req)
	if err != nil {
		return err
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	fmt.Println("reqJSON: => ", string(reqJSON))
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return err
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err
	}
	defer httpResp.Body.Close()

	// Read and parse the response
	return l.parseAIResponse(bookId, httpResp, req)
}

func (l *CreateMaintextLogic) parseAIResponse(bookId int64, resp *http.Response, req *types.CreateMaintextReq) error {
	if resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(resp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return err
		}

		var chunk struct {
			Content string                 `json:"content"`
			ExtBody map[string]interface{} `json:"ext_body"`
		}

		fmt.Println(string(body))

		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return err
		}

		l.saveToHistory(bookId, "long_main_text", chunk.Content, nil)

		// Stream response back to client
		flusher, ok := l.w.(http.Flusher)
		if !ok {
			fmt.Println("Streaming not supported")
			l.Error("Streaming not supported")
			return nil
		}

		extBodyJson, err := json.Marshal(chunk.ExtBody)
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return err
		}

		fixMsg := strings.ReplaceAll(chunk.Content, "\"", "\\\"")
		fixMsg = strings.ReplaceAll(fixMsg, "\n", "\\n")

		// fixBg := strings.ReplaceAll(string(extBodyJson), "\"", "\\\"")
		// fixBg = strings.ReplaceAll(fixBg, "\n", "\\n")

		jsonResp := fmt.Sprintf("{\"content\":\"%s\", \"ext_body\":%s}", fixMsg, string(extBodyJson))
		fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
		//fmt.Println("chunk.Outline: => ", string(extBodyJson))
		//fmt.Println("jsonResp: => ", jsonResp)
		flusher.Flush()
		return nil
	}
	return fmt.Errorf("AI service returned an error: %s", resp.Status)
}
