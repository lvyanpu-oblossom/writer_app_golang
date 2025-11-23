package ai

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

type CreateChapterOutlineLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	w      http.ResponseWriter
	r      *http.Request
}

// 生成章纲
func NewCreateChapterOutlineLogic(ctx context.Context, svcCtx *svc.ServiceContext, w http.ResponseWriter, r *http.Request) *CreateChapterOutlineLogic {
	return &CreateChapterOutlineLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		w:      w,
		r:      r,
	}
}

func (l *CreateChapterOutlineLogic) CreateChapterOutline(req *types.CreateChapterOutlineReq) (resp *types.CreateChapterOutlineResp, err error) {
	if req.BookType == "long" || req.BookType == "short" {
		assetValid, err := l.svcCtx.AppbaseClient.ValidateUserAsset(l.ctx)
		if err != nil {
			return nil, err
		}
		if !assetValid {
			return nil, config.ErrorWordcountNotEnough
		}
	}

	bookID, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		return nil, config.ErrorParameterInvalid
	}

	// 验证请求参数
	if bookID <= 0 {
		return nil, config.ErrorParameterInvalid
	}

	userID := middleware.GetUserID(l.ctx)
	if req.BookType == "autobiography" {
		book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookID)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
			return nil, err
		}

		var extra map[string]interface{}

		if book.Extra.Valid && book.Extra.String != "" {
			err := json.Unmarshal([]byte(book.Extra.String), &extra)
			if err != nil {
				logx.WithContext(l.ctx).Errorf("Unmarshal error: %v", err)
				return nil, err
			}
			err = l.svcCtx.BookModel.UpdateExtra(l.ctx, bookID, book.Extra.String, "resource_analysing")
			if err != nil {
				l.Error("Failed to update extra", logx.Field("error", err.Error()))
				return nil, err
			}
			err, _ = l.GetStoriesSync(extra, bookID)
			if err != nil {
				l.handleError(book.Id, extra)
				l.Error("Failed to get stories", logx.Field("error", err.Error()))
				return nil, err
			}
			//go l.HandleUploadMaterials(extra, book.Id)
		}
		return nil, nil
	}

	if req.Outline == "" {
		return nil, config.ErrorParameterInvalid
	}

	// 保存 outline 到数据库
	err = l.svcCtx.BookModel.UpdateOutline(l.ctx, bookID, req.Outline)
	if err != nil {
		l.Error("Failed to save outline to database", logx.Field("error", err.Error()))
		return nil, err
	}

	if !req.Stream {
		err, resp := l.makeAIRequest(req, bookID)
		if err != nil {
			l.Error("Failed to make AI request", logx.Field("error", err.Error()))
			return nil, err
		}
		return resp, nil
	} else {
		if req.BookType == "short" {
			return l.handleStreamingResponse(req, bookID)
		}
	}

	return &types.CreateChapterOutlineResp{}, nil
	// Handle streaming response
}

func (l *CreateChapterOutlineLogic) handleStreamingResponse(req *types.CreateChapterOutlineReq, bookID int64) (*types.CreateChapterOutlineResp, error) {
	// 打点逻辑
	recordReq, err := l.prepareRequestBody(req)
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

	// Prepare HTTP response for streaming
	l.w.Header().Set("Content-Type", "text/event-stream")
	l.w.Header().Set("Cache-Control", "no-cache")
	l.w.Header().Set("Connection", "keep-alive")
	l.w.WriteHeader(http.StatusOK)

	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/gen_detail_outlines", l.svcCtx.Config.ModelConf.ModelUrl)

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
	//fmt.Println("reqJSON: => ", string(reqJSON))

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
	var tempContent strings.Builder

	// Stream response back to client
	flusher, ok := l.w.(http.Flusher)
	if !ok {
		fmt.Println("Streaming not supported")
		l.Error("Streaming not supported")
		return nil, fmt.Errorf("streaming not supported")
	}

	validChapter := false
	validProfile := false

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
					Role    string `json:"role"`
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
			aiContentId := l.saveToHistory(bookID, modelName, fullContent.String(), req.Outline, recordReq)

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

		fixMsg := strings.ReplaceAll(chunk.Choices[0].Delta.Content, "\"", "\\\"")
		fixMsg = strings.ReplaceAll(fixMsg, "\n", "\\n")

		// Append to the full content
		fullContent.WriteString(chunk.Choices[0].Delta.Content)

		tempContent.WriteString(chunk.Choices[0].Delta.Content)

		if !validChapter {
			// 在到章节具体信息时才给前端返回
			index := strings.Index(tempContent.String(), "##")
			if index == -1 {
				continue
			} else {
				idx := strings.Index(chunk.Choices[0].Delta.Content, "##")
				if idx == -1 {
					idx = strings.Index(chunk.Choices[0].Delta.Content, "#")
					if idx != -1 {
						fixMsg = "#" + fixMsg[idx:]
					}
				} else {
					fixMsg = fixMsg[idx:]
				}
				tempContent.Reset()
				validChapter = true
			}
		} else {
			if !validProfile {
				// 到人物档案了
				index := strings.Index(tempContent.String(), "# 人")
				if index != -1 {
					idx := strings.Index(chunk.Choices[0].Delta.Content, "# 人")
					if idx != -1 {
						fixMsg = fixMsg[:idx]
					} else {
						idx = strings.Index(chunk.Choices[0].Delta.Content, " 人")
						if idx != -1 {
							fixMsg = fixMsg[:idx]
						} else {
							idx = strings.Index(chunk.Choices[0].Delta.Content, "人")
							if idx != -1 {
								fixMsg = fixMsg[:idx]
							}
						}
					}

					fmt.Println("fixMsg: => ", fixMsg, idx)
					validProfile = true
				}
			}

		}

		if validProfile {
			continue
		}

		// Stream the chunk to the client
		jsonResp := fmt.Sprintf("{\"content\":\"%s\"}", fixMsg)
		fmt.Fprintf(l.w, "data: %s\n\n", jsonResp)
		flusher.Flush()
	}

	if err := scanner.Err(); err != nil {
		l.Error("Error reading stream", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("error reading stream: %w", err)
	}

	fmt.Println("fullContent.String() => ", fullContent.String())

	l.saveChapterOutlines(bookID, fullContent.String())

	// Return an empty response since we've already written directly to the response writer
	return &types.CreateChapterOutlineResp{}, nil
}

func (l *CreateChapterOutlineLogic) prepareRequestBody(req *types.CreateChapterOutlineReq) (map[string]interface{}, error) {
	// Create the base request body

	streamStr := "false"

	if req.Stream {
		streamStr = "true"
	}

	reqBody := map[string]interface{}{
		"debug":             false,
		"outlines":          req.Outline,
		"outline":           req.Outline,
		"stream":            streamStr,
		"simple_background": req.SimpleBackground,
		"book_id":           req.BookId,
	}

	return reqBody, nil
}

func (l *CreateChapterOutlineLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}

func (l *CreateChapterOutlineLogic) saveToHistory(bookID int64, modelName, chapterOutline string, outline string, req map[string]interface{}) int64 {
	aiContentId := int64(0)
	if chapterOutline == "" {
		return aiContentId
	}

	// Create response JSON for history
	responseData := map[string]interface{}{
		"model_name": modelName,
		"content":    chapterOutline,
	}
	responseJSON, err := json.Marshal(responseData)
	if err != nil {
		l.Error("Failed to marshal history data", logx.Field("error", err.Error()))
		return aiContentId
	}

	markdown := util.InitMarkdown()
	sections, err := util.ParseMarkdown(markdown, chapterOutline)

	if err != nil {
		fmt.Println("Failed to parse markdown", err.Error())
		return aiContentId
	}

	chapterJson, profileJson := util.ParseChapterProfile(sections, 0)

	if chapterJson == "" || profileJson == "" {
		fmt.Println("Failed to parse chapter profile")
		return aiContentId
	}

	// Create AI content record
	aiContent := &model.AiContent{
		BookId:   bookID,
		Type:     "chapter_outline",
		Response: responseJSON,
		Extra: sql.NullString{
			String: "{" + "\"outline\":\"" + outline + "\"," + "\"chapter_json\":" + chapterJson + "," + "\"profile_json\":" + profileJson + "}",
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
		if req["parent_input_id"] != nil {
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
			"quantity": len([]rune(chapterOutline)),
			"extra": map[string]interface{}{
				"id":        contentId,
				"book_type": req["type"],
				"ai_type":   "chapter_outline",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return aiContentId
		}
	}

	return contentId
}
func (l *CreateChapterOutlineLogic) saveChapterOutlines(bookID int64, chapterOutline string) error {
	markdown := util.InitMarkdown()
	sections, err := util.ParseMarkdown(markdown, chapterOutline)
	//"# 故事类型\n\n古代职场言情医学传记\n\n# 章节摘要\n\n## 退婚之痛\n\n十六岁的叶玉珊，出身显赫的医学世家，自幼与王家长子王彦钧定亲。在王彦钧高中状元当日，其家族突然以门不当户不对为由单方面退婚。羞辱与屈辱瞬间击垮了叶玉珊，她决定离开京城，远赴边陲学习医术，用实力证明自己的价值。\n\n# 人物档案\n\n## 叶玉珊\n\n### 性格特点\n\n医学世家嫡女，军医 - 特征：聪明冷静，医术高超，有强烈的正义感\n\n### 语言风格\n\n坚韧、独立、善良")
	if err != nil {
		fmt.Println("Failed to parse markdown", err.Error())
		return err
	}

	fmt.Println("sections =>", sections)

	chapterJson, profileJson := util.ParseChapterProfile(sections, 0)

	if chapterJson == "" || profileJson == "" {
		fmt.Println("Failed to parse chapter profile")
		return err
	}

	err = l.svcCtx.BookModel.UpdateChapterOutlineAndProfile(l.ctx, bookID, chapterJson, profileJson)
	return err
}

// makeAIRequest sends the request to the AI service and processes the response
func (l *CreateChapterOutlineLogic) makeAIRequest(req *types.CreateChapterOutlineReq, bookId int64) (error, *types.CreateChapterOutlineResp) {
	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/api/gen_detail_outlines", l.svcCtx.Config.ModelConf.ModelUrl)

	// Create the request body
	reqBody, err := l.prepareRequestBody(req)
	if err != nil {
		return err, nil
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return err, nil
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err, nil
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err, nil
	}
	defer httpResp.Body.Close()

	// Read and parse the response
	return l.parseAIResponse(bookId, httpResp, req)
}

func (l *CreateChapterOutlineLogic) parseAIResponse(bookId int64, resp *http.Response, req *types.CreateChapterOutlineReq) (error, *types.CreateChapterOutlineResp) {
	// 打点逻辑
	recordReq, err := l.prepareRequestBody(req)
	if err != nil {
		return err, nil
	}
	recordReq["type"] = req.BookType
	if req.PreGenerateId != 0 {
		recordReq["pre_generate_id"] = req.PreGenerateId
	}
	if req.ParentInputId != 0 {
		recordReq["parent_input_id"] = req.ParentInputId
	}

	if resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(resp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return err, nil
		}

		fmt.Println("Response from AI service:", string(body))

		var chunk struct {
			ModelName string `json:"model"`
			Choices   []struct {
				Message struct {
					Content string `json:"content"`
					Role    string `json:"role"`
				} `json:"message"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
			Created int64                  `json:"created"`
			Usage   map[string]interface{} `json:"usage"`
		}
		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return err, nil
		}

		if chunk.Choices == nil || len(chunk.Choices) == 0 {
			fmt.Println("No choices in response")
			return err, nil
		}

		markdown := util.InitMarkdown()
		sections, err := util.ParseMarkdown(markdown, chunk.Choices[0].Message.Content)

		if err != nil {
			fmt.Println("Failed to parse markdown", err.Error())
			return err, nil
		}

		chapterJson, profileJson := util.ParseChapterProfile(sections, 0)

		if chapterJson == "" || profileJson == "" {
			fmt.Println("Failed to parse chapter profile")
			return err, nil
		}

		var Chapters []types.ChapterItem

		err = json.Unmarshal([]byte(chapterJson), &Chapters)

		if err != nil {
			fmt.Println("Failed to parse chapter profile", err.Error())
			return err, nil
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

			l.saveToHistory(bookId, modelName, chunk.Choices[0].Message.Content, req.Outline, recordReq)
		}

		err = l.svcCtx.BookModel.UpdateChapterOutlineAndProfile(l.ctx, bookId, chapterJson, profileJson)
		if err != nil {
			fmt.Println("Failed to update chapter outline and profile", err.Error())
			return err, nil
		}

		return nil, &types.CreateChapterOutlineResp{
			Chapters: Chapters,
		}
	} else {
		fmt.Println("Failed to get response:", resp.Status)
	}
	return nil, nil
}

func (l *CreateChapterOutlineLogic) makeAIRequestLong(req *types.CreateChapterOutlineReq, bookId int64) error {
	fmt.Println(6666)
	// Prepare request to AI service
	aiServiceURL := fmt.Sprintf("%s/generate/all_part_chapter_info", l.svcCtx.Config.ModelConf.LongBookModalUrl)
	fmt.Println("aiServiceURL => ", aiServiceURL)
	// Create the request body
	reqBody, err := l.prepareRequestBody(req)
	if err != nil {
		return err
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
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
	fmt.Println(httpResp.StatusCode)
	if httpResp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(httpResp.Body) // 读取响应体到字节数组
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return err
		}
		var chunk struct {
			Status string `json:"status"`
		}
		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		fmt.Println(777777, chunk.Status)
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return err
		}
		if chunk.Status != "ok" {
			fmt.Println("Failed to get response:", httpResp.Status)
			return err
		}

		return nil
	} else {
		fmt.Println("Failed to get response:", httpResp.Status)
		return err
	}
}

func (l *CreateChapterOutlineLogic) HandleUploadMaterials(extra map[string]interface{}, bookId int64) {
	if extra["source_contents"] == nil || len(extra["source_contents"].([]interface{})) < 1 {
		l.handleError(bookId, extra)
		return
	}

	//1.调取模型端素材上传接口 获得全部章节信息 stories: [{story}] （每个story数据包括该章节的 事件、非主人公的关键人物档案）# 注意 模型端返回的事件数据 目前仅能生成【事件描述】字段，事件每行的【主观时间】和【客观时间】字段没有，先暂时返回空，待用户自行填写保存。
	err, stories := l.GetStories(extra)
	if err != nil {
		l.Error("Failed to get stories", logx.Field("error", err.Error()))
		l.handleError(bookId, extra)
		return
	}

	var name string
	if extra["name"] != nil {
		name = extra["name"].(string)
	}

	for _, story := range stories {
		story = story["story"].(map[string]interface{})
		fmt.Println("GetProtagonistSetting => ", story)
		// 2. 每个章节story，调取模型端主人公角色的接口，获取每章节的主人公信息。
		protagonistSetting, err := l.GetProtagonistSetting(story, name)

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
func (l *CreateChapterOutlineLogic) handleError(bookId int64, extra map[string]interface{}) {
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

func (l *CreateChapterOutlineLogic) GetStoriesSync(extra map[string]interface{}, bookId int64) (error, []map[string]interface{}) {
	aiServiceURL := l.svcCtx.Config.ModelConf.StoriesModelUrl + "/get/stories"
	fmt.Println("aiServiceURL => ", aiServiceURL)
	// Create the request body
	reqBody := map[string]interface{}{
		"protagonist": extra["name"],
		"text_list":   extra["source_contents"],
		"direct":      false, //仅返回测试示例
		"url":         fmt.Sprintf("%s/writer/book/%d/ai/get_stories", l.svcCtx.Config.WriterService.URL, bookId),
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
			Success bool `json:"success"`
		}

		err = json.Unmarshal(body, &chunk) // 解析JSON到map或结构体中
		fmt.Println(777777, chunk.Success)
		if err != nil {
			fmt.Println("Error parsing JSON:", err)
			return err, nil
		}

		if !chunk.Success {
			return errors.New("failed to get response from AI service: " + string(body)), nil
		}

		return nil, nil
	} else {
		fmt.Println("Failed to get response:", httpResp.Status)
		return errors.New("httpResp.StatusCode"), nil
	}
}

func (l *CreateChapterOutlineLogic) GetStories(extra map[string]interface{}) (error, []map[string]interface{}) {
	aiServiceURL := l.svcCtx.Config.ModelConf.StoriesModelUrl + "/get/stories"
	fmt.Println("aiServiceURL => ", aiServiceURL)
	// Create the request body
	reqBody := map[string]interface{}{
		"text_list": extra["source_contents"],
		"direct":    true, //仅返回测试示例
	}

	// Convert to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
		return err, nil
	}

	// Create HTTP request
	httpReq, err := l.createHTTPRequestNoCtx(aiServiceURL, reqJSON)
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return err, nil
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return err, nil
	}
	defer httpResp.Body.Close()
	fmt.Println(httpResp.StatusCode)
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
		return err, nil
	}
}

// 获取文风特征
func (l *CreateChapterOutlineLogic) GetStyle(text string, tag string) (error, string) {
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
	httpReq, err := l.createHTTPRequestNoCtx(aiServiceURL, reqJSON)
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
		return err, ""
	}

	return nil, ""
}

// 获取主人公角色
func (l *CreateChapterOutlineLogic) GetProtagonistSetting(story map[string]interface{}, name string) (ProtagonistSetting, error) {
	aiServiceURL := l.svcCtx.Config.ModelConf.ModelUrl + "/api/character"
	fmt.Println("aiServiceURL => ", aiServiceURL)
	reqBody := map[string]interface{}{
		"story": story,
		"name":  name,
	}

	respBody, code, err := util.HttpPostJsonObject(aiServiceURL, reqBody)
	if err != nil {
		l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
		return ProtagonistSetting{}, err
	}

	if code != http.StatusOK {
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

// // 主人公角色设置
// type ProtagonistSetting struct {
// 	Name                   string `json:"name"`
// 	PersonalInformation    string `json:"personal_information"`
// 	InnerWorld             string `json:"inner_world"`
// 	CharacterRelationships string `json:"character_relationships"`
// }

// // 返回的主人公角色设置
// type ProtagonistSettingResponse struct {
// 	ProtagonistSetting ProtagonistSetting `json:"protagonist_setting"`
// }

func (l *CreateChapterOutlineLogic) createHTTPRequestNoCtx(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))

	httpReq, err := http.NewRequest(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}
