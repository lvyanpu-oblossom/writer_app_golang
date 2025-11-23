package ai

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/util"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AssistantLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

// AI助手
func NewAssistantLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *AssistantLogic {
	return &AssistantLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}

func (l *AssistantLogic) Assistant(req *types.AssistantReq) (resp *types.AssistantRsp, err error) {
	assetValid, err := l.svcCtx.AppbaseClient.ValidateUserAsset(l.ctx)
	if err != nil {
		return nil, err
	}
	if !assetValid {
		return nil, config.ErrorWordcountNotEnough
	}

	bookID := req.BookID

	return l.handleStreamingResponse(req, bookID)
}

func (l *AssistantLogic) handleStreamingResponse(req *types.AssistantReq, bookID int64) (*types.AssistantRsp, error) {
	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	// 根据modelName匹配请求地址
	modelInfo := l.svcCtx.Config.AssistantModel.GetByModel(req.ModelName)
	if modelInfo == nil {
		return nil, config.ErrorParameterInvalid
	}
	llmApi := l.svcCtx.Config.LLMApi.GetByRegion(modelInfo.Region)
	if llmApi == nil {
		return nil, config.ErrorParameterInvalid
	}

	// 获取用户ID并保存用户问题到messages表
	userID := middleware.GetUserID(l.ctx)

	if userID == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "用户未登录")
	}

	// Prepare request to AI service
	aiServiceURL := llmApi.Url

	// Create the request body
	reqBody := map[string]interface{}{
		"stream": true,
		"model":  modelInfo.Model,
	}
	// 构建messages列表
	messages := []map[string]interface{}{
		{
			"role":    "system",
			"content": "现在，你是一个专业的AI小说创作助手。你精通各类小说创作（如玄幻、科幻、悬疑、言情、历史等），能深度剖析并解决写作过程中遇到的各类难题（如构思、大纲、人物塑造、情节冲突、世界观设定、文笔优化、卡文突破等）。更重要的是，你擅长自然、有趣、富有启发性的对话，能像一位经验丰富的写作伙伴一样，通过循循善诱的提问、讨论和建议，主动引导并辅助我一步步构思和完善我的小说项目。让我们开始吧！",
		},
	}

	historyMessages, err := model.GetRecentMessagesByUserAndBook(l.svcCtx.DB, l.ctx, userID, bookID, 6)
	if err != nil {
		l.Error("Failed to get history messages", logx.Field("error", err.Error()))
	} else {
		if len(historyMessages) > 0 {
			for i := len(historyMessages) - 1; i >= 0; i-- {
				msg := historyMessages[i]
				messages = append(messages, map[string]interface{}{
					"role":    msg.Role,
					"content": msg.Content,
				})
			}
		}
	}

	// 添加用户最新问题
	messages = append(messages, map[string]interface{}{
		"role":    "user",
		"content": req.Content,
	})

	reqBody["messages"] = messages

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	fmt.Println("aiServiceURL: => ", aiServiceURL)

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	// 添加Bearer Token验证
	if llmApi.Key != "" {
		httpReq.Header.Set("Authorization", "Bearer "+llmApi.Key)
	}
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

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", httpResp.StatusCode)
	}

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

		if chunk.Choices == nil || len(chunk.Choices) == 0 {
			continue
		}

		if strings.TrimSpace(chunk.Choices[0].Delta.Content) == "" {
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

	userMessage := &model.Message{
		BookId:    bookID,
		UserId:    userID,
		Role:      "user",
		Content:   req.Content,
		Model:     modelInfo.Model,
		ModelType: req.ModelName,
		Likes:     0,
	}
	_, err = model.CreateMessage(l.svcCtx.DB, l.ctx, userMessage)
	if err != nil {
		l.Error("Failed to save user message", logx.Field("error", err.Error()))
	}

	assistantMessage := &model.Message{
		BookId:    bookID,
		UserId:    userID,
		Role:      "assistant",
		Content:   fullContent.String(),
		Model:     modelInfo.Model,
		ModelType: req.ModelName,
		Likes:     0,
	}
	aiContentId := l.saveToMessage(assistantMessage, req)
	if aiContentId == 0 {
		fmt.Println("Failed to save to history")
	} else {
		jsonResp := fmt.Sprintf("{\"content\":\"\", \"id\":%d }", aiContentId)
		fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
		flusher.Flush()
	}

	// Return an empty response since we've already written directly to the response writer
	return &types.AssistantRsp{}, nil
}

func (l *AssistantLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	return httpReq, nil
}

func (l *AssistantLogic) saveToMessage(msg *model.Message, req *types.AssistantReq) int64 {
	aiContentId := int64(0)
	if msg.Content == "" {
		return aiContentId
	}
	msg, err := model.CreateMessage(l.svcCtx.DB, l.ctx, msg)
	if err != nil {
		l.Error("Failed to save assistant message", logx.Field("error", err.Error()))
		return aiContentId
	}

	if util.IsConsumeAsset(req.BookType) {
		err = l.svcCtx.AppbaseClient.CalcWordCountConsume(l.ctx, map[string]interface{}{
			"quantity": len([]rune(msg.Content)),
			"extra": map[string]interface{}{
				"id":        msg.Id,
				"book_type": req.BookType,
				"ai_type":   "assistant",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return aiContentId
		}
	}

	return msg.Id
}
