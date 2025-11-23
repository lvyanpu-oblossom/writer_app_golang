package writer

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

type CreateBookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建作品
func NewCreateBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBookLogic {
	return &CreateBookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateBookLogic) CreateBook(req *types.CreateBookReq) (resp *types.CreateBookResp, err error) {
	// 获取用户ID
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "用户未登录")
	}

	// err, bookCount := l.svcCtx.BookModel.GetBookCounts(l.ctx, userID)
	// if err != nil {
	// 	logx.WithContext(l.ctx).Errorf("Get book count error: %v", err)
	// 	return nil, err
	// }

	//userName := middleware.GetUserName(l.ctx)
	// bookName := userName + "的第" + strconv.FormatInt(bookCount+1, 10) + "篇作品"
	bookName := "未命名作品"
	if req.BookName != "" {
		bookName = req.BookName
	}

	// 创建新书
	book := &model.Book{
		Name:     bookName,
		BookType: req.BookType,
		UserId:   userID,
	}

	if req.Extra != nil && req.BookType == "autobiography" {
		book.Status = sql.NullString{
			String: "resource_analysing",
			Valid:  true,
		}

		extraStr, err := json.Marshal(req.Extra)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("Marshal extra error: %v", err)
			return nil, err
		}

		book.Extra = sql.NullString{
			String: string(extraStr),
			Valid:  true,
		}
	}

	if book.BookType == "" {
		book.BookType = "short" // 默认类型
	}

	// 插入数据库
	result, err := l.svcCtx.BookModel.Insert(l.ctx, book)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Insert book error: %v", err)
		return nil, err
	}

	fmt.Println("create book Success")

	// 获取新书ID
	id, err := result.LastInsertId()
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Get last insert id error: %v", err)
		return nil, err
	}

	book.Id = id

	if req.Extra != nil && req.BookType == "autobiography" {
		book.Name = req.BookName

		//go l.HandleUploadMaterials(req.Extra, book.Id)
		err, _ := l.GetStoriesSync(req.Extra, book.Id)
		if err != nil {
			l.handleError(book.Id, req.Extra)
			logx.WithContext(l.ctx).Errorf("Get stories error: %v", err)
			return nil, err
		}

		resp = &types.CreateBookResp{
			Book: types.BookInfo{
				BookType:  book.BookType,
				Id:        book.Id,
				Name:      book.Name,
				CreatedAt: config.FormatTime(book.CreatedAt),
				UpdatedAt: config.FormatTime(book.UpdatedAt),
				Chapters:  nil,
				Status:    book.Status.String,
			},
		}

		return resp, nil
	}

	title := "第一章"

	chapter := &model.Chapter{
		BookId: id,
		Title:  title,
	}

	// 插入数据库
	result, err = l.svcCtx.ChapterModel.Insert(l.ctx, chapter)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Insert chapter error: %v", err)
		return nil, err
	}

	// 获取新书ID
	c_id, err := result.LastInsertId()
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Get last insert id error: %v", err)
		return nil, err
	}

	var chapters []types.ChapterInfo
	chapters = append(chapters, types.ChapterInfo{
		Id:      c_id,
		BookId:  id,
		Title:   title,
		Content: "",
	})

	err = l.svcCtx.BookModel.UpdateBookWordCount(l.ctx, l.svcCtx.DB, book.Id)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Update book wordcount error: %v", err)
		return nil, err
	}

	// 构建响应
	resp = &types.CreateBookResp{
		Book: types.BookInfo{
			BookType:  book.BookType,
			Id:        book.Id,
			Name:      book.Name,
			CreatedAt: config.FormatTime(book.CreatedAt),
			UpdatedAt: config.FormatTime(book.UpdatedAt),
			Chapters:  chapters,
		},
	}

	return resp, nil
}

func (l *CreateBookLogic) GetStoriesSync(extra map[string]interface{}, bookId int64) (error, []map[string]interface{}) {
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

func (l *CreateBookLogic) HandleUploadMaterials(extra map[string]interface{}, bookId int64) {
	if extra["error"] != nil {
		l.handleError(bookId, extra)
		return
	}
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

func (l *CreateBookLogic) handleError(bookId int64, extra map[string]interface{}) {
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
func (l *CreateBookLogic) GetStories(extra map[string]interface{}) (error, []map[string]interface{}) {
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

func (l *CreateBookLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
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
func (l *CreateBookLogic) GetStyle(text string, tag string) (error, string) {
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

	return nil, ""
}

// 获取主人公角色
func (l *CreateBookLogic) GetProtagonistSetting(story map[string]interface{}, name string) (ProtagonistSetting, error) {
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
