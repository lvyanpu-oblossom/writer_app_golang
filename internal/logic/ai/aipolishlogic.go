package ai

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type AiPolishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

func NewAiPolishLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *AiPolishLogic {
	return &AiPolishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}

// AiPolish handles the AI polish/rewrite request
func (l *AiPolishLogic) AiPolish(req *types.PolishReq) (resp *types.AiContentResp, err error) {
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

	// 检查用户账户余额是否<10
	token := middleware.GetToken(l.ctx)
	if req.BookType == "autobiography" {
		balance, err := GetBalance(l.ctx, token)
		if err != nil {
			return nil, err
		}
		if balance < BalanceLimit {
			return nil, config.NewCodeError(http.StatusBadRequest, "账户余额低于10元，请充值")
		}
	}

	// Check if streaming is requested
	if req.Stream {
		return l.handleStreamingResponse(req, bookID)
	}
	return &types.AiContentResp{}, nil
}

// handleStreamingResponse processes a streaming response from the AI service
func (l *AiPolishLogic) handleStreamingResponse(req *types.PolishReq, bookID int64) (*types.AiContentResp, error) {
	// 打点逻辑
	recordReq, err := l.prepareRequestBody(req)
	if err != nil {
		return nil, err
	}
	recordReq["stream"] = "true"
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
	aiServiceURL := fmt.Sprintf("%s/api/rewriter/%s", l.svcCtx.Config.ModelConf.ModelUrl, req.ModelName)

	// Create the request body
	reqBody, err := l.prepareRequestBody(req)
	if err != nil {
		return nil, err
	}

	// Ensure streaming is enabled for the AI service request
	reqBody["stream"] = "true"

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

	wordCount := 0
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimPrefix(line, "data:")
		fmt.Println("line: => ", line)
		if len(line) == 0 {
			continue
		}

		// Parse the line as JSON
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Model   string                 `json:"model"`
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

			if chunk.Model != "" {
				recordReq["model_name"] = chunk.Model
			}
			if chunk.Created != 0 {
				recordReq["latency"] = util.CalcTime(chunk.Created)
			}

			aiContentId := l.saveToHistory(bookID, req.ModelName, fullContent.String(), recordReq)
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
		wordCount += len([]rune(chunk.Choices[0].Delta.Content))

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

	if req.BookType == "autobiography" {
		token := middleware.GetToken(l.ctx)
		userID := middleware.GetUserID(l.ctx)
		book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookID)
		if err != nil {
			return nil, err
		}
		modelName := ""        // TODO
		tokenCount := int64(0) // TODO
		processContinuationAndRewritingAmount(token, l.svcCtx.BookModel, book, int64(wordCount), modelName, tokenCount, "polish")
	}

	// Return an empty response since we've already written directly to the response writer
	return &types.AiContentResp{}, nil
}

// prepareRequestBody creates the request body for the AI service
func (l *AiPolishLogic) prepareRequestBody(req *types.PolishReq) (map[string]interface{}, error) {

	generateType := "novel"

	if req.BookType == "autobiography" {
		generateType = "autobiography"
	}

	// Create the base request body
	reqBody := map[string]interface{}{
		"content":      req.Content,
		"stream":       true, // Always use streaming for model API calls
		"rewrite_type": req.RewriteType,
		"prompt":       req.Prompt,
		"shot":         req.Shot,
		"generateType": generateType,
	}

	// Add optional fields if provided
	// if req.RewriteType != "" {
	// 	reqBody["rewrite_type"] = req.RewriteType
	// }

	// if req.Prompt != "" {
	// 	reqBody["prompt"] = req.Prompt
	// }

	// if req.Shot != "" {
	// 	reqBody["shot"] = req.Shot
	// }

	return reqBody, nil
}

// makeAIRequest sends the request to the AI service and processes the response
func (l *AiPolishLogic) makeAIRequest(req *types.PolishReq) (*struct {
	Code    int    `json:"code"`
	Content string `json:"content"`
}, error) {
	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/rewrite/%s", l.svcCtx.Config.ModelConf.ModelUrl, req.ModelName)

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

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		return nil, err
	}

	// Send the request
	return l.sendRequestAndParseResponse(httpReq)
}

// createHTTPRequest creates a new HTTP request with proper headers
func (l *AiPolishLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

// sendRequestAndParseResponse sends the HTTP request and parses the response
func (l *AiPolishLogic) sendRequestAndParseResponse(httpReq *http.Request) (*struct {
	Code    int    `json:"code"`
	Content string `json:"content"`
}, error) {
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

	// Use a buffer to accumulate the full content
	var fullContent strings.Builder
	var lastError error

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		// Parse the line as JSON
		var chunk struct {
			Code    int    `json:"code"`
			Content string `json:"content"`
		}

		if err := json.Unmarshal([]byte(line), &chunk); err != nil {
			l.Error("Failed to parse chunk", logx.Field("error", err.Error()), logx.Field("line", line))
			lastError = err
			continue
		}

		// Check for errors in the chunk
		if chunk.Code != 0 {
			l.Error("AI service returned error in chunk", logx.Field("code", chunk.Code))
			lastError = fmt.Errorf("AI service error, code: %d", chunk.Code)
			continue
		}

		// Append to the full content
		fullContent.WriteString(chunk.Content)
	}

	if err := scanner.Err(); err != nil {
		l.Error("Error reading stream", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("error reading stream: %w", err)
	}

	// If we had an error and didn't get any content, return the error
	if lastError != nil && fullContent.Len() == 0 {
		return nil, lastError
	}

	// Return the combined content
	return &struct {
		Code    int    `json:"code"`
		Content string `json:"content"`
	}{
		Code:    0,
		Content: fullContent.String(),
	}, nil
}

// saveToHistory saves the AI-generated content to history
func (l *AiPolishLogic) saveToHistory(bookID int64, modelName, content string, req map[string]interface{}) int64 {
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
		Type:     "polish",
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
				"book_type": req["type"],
				"ai_type":   "polish",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return aiContentId
		}
	}

	return contentId
}
