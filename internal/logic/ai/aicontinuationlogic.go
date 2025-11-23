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

type AiContinuationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

func NewAiContinuationLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *AiContinuationLogic {
	return &AiContinuationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}

// AiContinuation handles the AI text continuation request
func (l *AiContinuationLogic) AiContinuation(req *types.ContinuationReq) (resp *types.AiContentResp, err error) {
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
	chapterID := req.ChapterID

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

	var currentChapter *model.Chapter = nil

	if req.ChapterID != 0 && req.ChapterContent != "" {
		currentChapter = &model.Chapter{
			Content: sql.NullString{
				String: req.ChapterContent,
				Valid:  true,
			},
			Id: req.ChapterID,
		}
		err := l.svcCtx.ChapterModel.UpdateChapterContent(l.ctx, currentChapter)
		if err != nil {
			return nil, fmt.Errorf("failed to update chapter content: %w", err)
		}
	} else {
		// Get chapter content
		currentChapter, err = l.svcCtx.ChapterModel.FindOne(l.ctx, chapterID)
		if err != nil {
			return nil, fmt.Errorf("failed to get chapter: %w", err)
		}
	}

	if currentChapter == nil {
		return nil, config.ErrorChapterNotFound
	}

	// currentChapter := &model.Chapter{
	// 	Content: req.ChapterContent,
	// }

	// Extract content before and after insertion point
	contentPre, contentAfter, err := l.extractContentForAI(bookID, chapterID, currentChapter, req.ContinuationPosition)
	if err != nil {
		l.Error("Failed to extract content", logx.Field("error", err.Error()))
	}

	// Get book type
	book := l.getBookType(bookID)

	// Check if streaming is requested
	if req.Stream {
		return l.handleStreamingResponse(req, contentPre, contentAfter, book.BookType, bookID)
	}

	return &types.AiContentResp{}, nil

	/*
		// Handle non-streaming response
		aiResp, err := l.makeAIRequest(req, contentPre, contentAfter, book.BookType)
		if err != nil {
			return nil, err
		}

		// Save to history
		l.saveToHistory(bookID, req.ModelName, aiResp.Content, nil)

		if req.BookType == "autobiography" {
			modelName := ""        // TODO
			tokenCount := int64(0) // TODO
			processContinuationAndRewritingAmount(token, l.svcCtx.BookModel, book, int64(len([]rune(aiResp.Content))), modelName, tokenCount)
		}

		return &types.AiContentResp{
			Content: aiResp.Content,
		}, nil
	*/
}

// handleStreamingResponse processes a streaming response from the AI service
func (l *AiContinuationLogic) handleStreamingResponse(
	req *types.ContinuationReq,
	contentPre, contentAfter, bookType string,
	bookID int64,
) (*types.AiContentResp, error) {

	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/write_goon/%s", l.svcCtx.Config.ModelConf.ModelUrl, req.ModelName)

	fmt.Println("aiServiceURL => ", aiServiceURL)

	generateType := "novel"

	if bookType == "autobiography" {
		generateType = "autobiography"
	}

	// Create the request body
	reqBody := map[string]interface{}{
		"content_pre":   contentPre,
		"content_after": contentAfter,
		"next_story":    req.NextStory,
		"write_request": req.WriteRequest,
		"type":          bookType,
		"length":        req.Length,
		"stream":        "true", // Ensure streaming is enabled for the AI service request
		"generate_type": generateType,
	}

	recordReq := map[string]interface{}{
		"content_pre":   contentPre,
		"content_after": contentAfter,
		"next_story":    req.NextStory,
		"write_request": req.WriteRequest,
		"type":          bookType,
		"length":        req.Length,
		"stream":        "true", // Ensure streaming is enabled for the AI service request
		"generate_type": generateType,
	}

	if req.PreGenerateId != 0 {
		recordReq["pre_generate_id"] = req.PreGenerateId
	}

	fmt.Println("reqBody => ", reqBody)

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	// Create and send HTTP request
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, aiServiceURL, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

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
		l.Error("Streaming not supported")
		return nil, fmt.Errorf("streaming not supported")
	}

	wordCount := 0
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimPrefix(line, "data:")
		fmt.Println("line => ", line)
		if len(line) == 0 {
			continue
		}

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
		jsonResp := fmt.Sprintf("{\"content\":\"%s\" }", fixMsg)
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
		processContinuationAndRewritingAmount(token, l.svcCtx.BookModel, book, int64(wordCount), modelName, tokenCount, "continuation")
	}
	// Return an empty response since we've already written directly to the response writer
	// This is just to satisfy the interface, but the actual response has already been sent
	return &types.AiContentResp{}, nil
}

// extractContentForAI gets content before and after insertion point with lookups to adjacent chapters if needed
func (l *AiContinuationLogic) extractContentForAI(bookID, chapterID int64, chapter *model.Chapter, position int) (string, string, error) {
	const maxLength = 1000

	// Extract content before insertion point
	contentPre := l.extractContentPre(bookID, chapterID, chapter, position, maxLength)

	// Extract content after insertion point
	contentAfter := l.extractContentAfter(bookID, chapterID, chapter, position, maxLength)

	return contentPre, contentAfter, nil
}

// extractContentPre gets content before the insertion point
func (l *AiContinuationLogic) extractContentPre(bookID, chapterID int64, chapter *model.Chapter, position, maxLength int) string {
	content := ""
	if chapter.Content.Valid {
		content = chapter.Content.String
	}

	runeContent := []rune(content)

	if position > len(runeContent) {
		position = len(runeContent)
	}

	runeContentPre := runeContent[:position]
	contentPre := string(runeContentPre)

	// 没有选中内容时，默认续写光标前的此章节内容
	/*
		// If less than maxLength chars, try to get content from previous chapter
		if len(runeContentPre) < maxLength {
			prevContent := l.getPreviousChapterContent(bookID, chapterID)
			runePrevContent := []rune(prevContent)
			remainingLength := maxLength - len(runeContentPre)

			if len(runePrevContent) > 0 {
				if len(runePrevContent) > remainingLength {
					// Take only what we need from end of previous chapter
					contentPre = string(runePrevContent[len(runePrevContent)-remainingLength:]) + contentPre
				} else {
					contentPre = prevContent + contentPre
				}
			}
		}
		runeContentPre = []rune(contentPre)

		// Limit to max length
		if len(runeContentPre) > maxLength {
			contentPre = string(runeContentPre[len(runeContentPre)-maxLength:])
		}
	*/

	return contentPre
}

// extractContentAfter gets content after the insertion point
func (l *AiContinuationLogic) extractContentAfter(bookID, chapterID int64, chapter *model.Chapter, position, maxLength int) string {
	content := ""
	if chapter.Content.Valid {
		content = chapter.Content.String
	}

	runeContent := []rune(content)

	if position > len(runeContent) {
		position = len(runeContent)
	}

	contentAfter := ""
	if position < len(runeContent) {
		contentAfter = string(runeContent[position:])
	}

	runeContentAfter := []rune(contentAfter)

	// If less than maxLength chars, try to get content from next chapter
	if len(runeContentAfter) < maxLength {
		nextContent := l.getNextChapterContent(bookID, chapterID)
		runeNextContent := []rune(nextContent)
		remainingLength := maxLength - len(runeContentAfter)

		if len(runeNextContent) > 0 {
			if len(runeNextContent) > remainingLength {
				// Take only what we need from beginning of next chapter
				contentAfter = contentAfter + string(runeNextContent[:remainingLength])
			} else {
				contentAfter = contentAfter + nextContent
			}
		}
	}

	runeContentAfter = []rune(contentAfter)

	// Limit to max length
	if len(runeContentAfter) > maxLength {
		contentAfter = string(runeContentAfter[:maxLength])
	}

	return contentAfter
}

// getPreviousChapterContent finds the previous chapter and returns its content
func (l *AiContinuationLogic) getPreviousChapterContent(bookID, chapterID int64) string {
	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, bookID, false)
	if err != nil || len(chapters) == 0 {
		return ""
	}

	for i, ch := range chapters {
		if ch.Id == chapterID && i > 0 {
			// Get previous chapter content
			prevChapter, err := l.svcCtx.ChapterModel.FindOne(l.ctx, chapters[i-1].Id)
			if err == nil && prevChapter != nil {
				tempContent := ""
				if prevChapter.Content.Valid {
					tempContent = prevChapter.Content.String
				}
				return tempContent
			}
			break
		}
	}

	return ""
}

// getNextChapterContent finds the next chapter and returns its content
func (l *AiContinuationLogic) getNextChapterContent(bookID, chapterID int64) string {
	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, bookID, false)
	if err != nil || len(chapters) == 0 {
		return ""
	}

	for i, ch := range chapters {
		if ch.Id == chapterID && i < len(chapters)-1 {
			// Get next chapter content
			nextChapter, err := l.svcCtx.ChapterModel.FindOne(l.ctx, chapters[i+1].Id)
			if err == nil && nextChapter != nil {
				tempContent := ""
				if nextChapter.Content.Valid {
					tempContent = nextChapter.Content.String
				}
				return tempContent
			}
			break
		}
	}

	return ""
}

// getBookType retrieves the book type or returns a default value
func (l *AiContinuationLogic) getBookType(bookID int64) *model.Book {
	userID := middleware.GetUserID(l.ctx)
	book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookID)
	if err != nil {
		l.Error("Failed to get book", logx.Field("error", err.Error()))
		return &model.Book{BookType: "short"} // Default to "short" if can't get book type
	}
	return book
}

// makeAIRequest sends the request to the AI service and processes the response
func (l *AiContinuationLogic) makeAIRequest(req *types.ContinuationReq, contentPre, contentAfter, bookType string) (*struct {
	Code    int    `json:"code"`
	Content string `json:"content"`
}, error) {
	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/write_goon/%s", l.svcCtx.Config.ModelConf.ModelUrl, req.ModelName)

	// Create the request body
	reqBody := map[string]interface{}{
		"content_pre":   contentPre,
		"content_after": contentAfter,
		"next_story":    req.NextStory,
		"write_request": req.WriteRequest,
		"type":          bookType,
		"length":        req.Length,
		"stream":        true, // Always use streaming for model API calls
	}

	fmt.Println("reqBody => ", reqBody)

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	// Create and send HTTP request
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, aiServiceURL, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	// Read and parse the response
	return l.parseAIResponse(httpResp)
}

// parseAIResponse reads and parses the AI service response
func (l *AiContinuationLogic) parseAIResponse(httpResp *http.Response) (*struct {
	Code    int    `json:"code"`
	Content string `json:"content"`
}, error) {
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
func (l *AiContinuationLogic) saveToHistory(bookID int64, modelName, content string, req map[string]interface{}) int64 {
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
		Type:     "continuation",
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
				"ai_type":   "continuation",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return aiContentId
		}
	}

	return contentId
}
