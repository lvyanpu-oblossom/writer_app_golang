package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateChapterOutlineLongLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 生成章纲Long
func NewCreateChapterOutlineLongLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateChapterOutlineLongLogic {
	return &CreateChapterOutlineLongLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateChapterOutlineLongLogic) CreateChapterOutlineLong(req *types.CreateChapterOutlineLongReq) (resp *types.CreateChapterOutlineLongResp, err error) {
	res := &types.CreateChapterOutlineLongResp{Content: ""}
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, fmt.Errorf("userID is empty")
	}

	assetValid, err := l.svcCtx.AppbaseClient.ValidateUserAsset(l.ctx)
	if err != nil {
		return nil, err
	}
	if !assetValid {
		return nil, config.ErrorWordcountNotEnough
	}

	book, err := model.GetLongBookExtra(l.svcCtx.DB, l.ctx, userID, req.BookID)
	if err != nil {
		fmt.Println("GetLongBookExtra error: ", err)
		return nil, err
	}
	extra := map[string]interface{}{}

	if book.Extra.Valid {
		err = json.Unmarshal([]byte(book.Extra.String), &extra)
		if err != nil {
			fmt.Println("book.Extra error: ", err)
			return nil, err
		}
	}

	// 获取当前章节
	number := 1
	if req.Extra != nil && req.Extra["Number"] != nil {
		switch num := req.Extra["Number"].(type) {
		case int:
			number = num
		case json.Number:
			// Convert json.Number to int
			numInt, err := num.Int64()
			if err != nil {
				fmt.Println("Error converting json.Number to int: ", err)
				return nil, err
			}
			number = int(numInt)
		default:
			return nil, fmt.Errorf("unexpected type for Number: %T", num)
		}
	}

	// 判断是否生成过
	currContent, err := model.GetLongAIContentByNumber(l.svcCtx.DB, l.ctx, req.BookID, number)
	if err != nil {
		fmt.Println("GetLongAIContentByNumber error: ", err)
		return nil, err
	}

	// 保存章纲到ai_content表
	updateData := &model.LongAIContentFields{
		Id:            0,
		BookId:        req.BookID,
		Likes:         0,
		ParentInputId: number,
		Type:          "",
		Extra:         "",
		Status:        "chapter_generating",
	}

	res.Status = "chapter_generating"

	if currContent == nil {
		content, err := model.CreateLongAIContent(l.svcCtx.DB, l.ctx, updateData)
		if err != nil {
			fmt.Println("CreateLongAIContent error: ", err)
			return nil, err
		}
		res.Id = content.Id
	} else {
		// 更新章节信息
		updateData.Id = currContent.Id
		err := model.UpdateLongAIContentFields(l.svcCtx.DB, l.ctx, updateData)
		if err != nil {
			fmt.Println("UpdateLongAIContentFields error: ", err)
			return nil, err
		}
		res.Id = currContent.Id
	}

	fmt.Println("debug  => ")

	if req.Debug {
		res.Content = "章纲内容"
		res.Status = "chapter_failed"
		l.HandleError(req, res.Id)
		return res, nil
	}

	aiReq := map[string]interface{}{}
	// 如果章节大于1 取上个章节的response
	if number > 1 {
		preContent, err := model.GetLongAIContentByNumber(l.svcCtx.DB, l.ctx, req.BookID, number-1)
		if err != nil {
			fmt.Println("GetLongAIContentByNumber error: ", err)
			return nil, err
		}
		if preContent == nil {
			return nil, fmt.Errorf("缺少上一章节")
		}
		tempRes := map[string]interface{}{}
		err = json.Unmarshal(preContent.Response, &tempRes)
		if err != nil {
			fmt.Println("tempRes error: ", err)
			return nil, err
		}
		// 处理 chapter 字段的类型转换
		if chapterData, exists := tempRes["chapter"]; exists {
			// 如果 chapter 是 map 类型，直接赋值
			if chapterMap, ok := chapterData.(map[string]interface{}); ok {
				aiReq = chapterMap
				err = nil
			} else {
				// 如果是字符串，尝试解析 JSON
				chapterStr := fmt.Sprintf("%v", chapterData)
				err = json.Unmarshal([]byte(chapterStr), &aiReq)
			}
		} else {
			err = fmt.Errorf("chapter field not found")
		}
		if err != nil {
			fmt.Println("tempRes error: ", err)
			return nil, err
		}

	} else {
		chapterOut := []map[string]interface{}{}
		err = json.Unmarshal([]byte(book.ChapterOut.String), &chapterOut)
		if err != nil {
			fmt.Println("tempRes error: ", err)
			return nil, err
		}
		// 初始化章节信息
		aiReq = map[string]interface{}{
			"world_setting":   extra["world_setting"],
			"section_outline": chapterOut,
			// "story_character_data": extra["story_character_data"],
			// "engine_data":          extra["engine_data"],
			// "world_data":           extra["world_data"],
			"event_index":         0,
			"time_interval_index": 0,
			"section_index":       0,
		}
	}

	aiReq["callback_url"] = fmt.Sprintf("%s/writer/book/%d/ai/chapter_outline/callback", l.svcCtx.Config.WriterService.URL, res.Id)

	// 调用ai接口生成章纲
	resps, err := l.svcCtx.AiClient.GenerateChapterOutline(aiReq, l.ctx)
	fmt.Println(888888)
	fmt.Println("resps => ", resps)
	if err != nil {
		l.HandleError(req, res.Id)
		fmt.Println("GenerateChapterOutline error: ", err)
		return nil, err
	}

	request := map[string]interface{}{
		"chapter": aiReq,
	}

	requestBytes, err := json.Marshal(request)
	if err != nil {
		l.HandleError(req, res.Id)
		fmt.Println("Marshal request error: ", err)
		return nil, err
	}

	err = model.UpdateLongAIContentFields(l.svcCtx.DB, l.ctx, &model.LongAIContentFields{
		Id:      res.Id,
		BookId:  req.BookID,
		Likes:   0,
		Type:    "",
		Request: json.RawMessage(requestBytes),
		Extra:   "",
	})

	if err != nil {
		l.HandleError(req, res.Id)
		fmt.Println("UpdateLongAIContentFields error: ", err)
		return nil, err
	}

	if req.Debug {
		l.HandleError(req, res.Id)
		return &types.CreateChapterOutlineLongResp{Content: "章纲内容"}, nil
	}

	// err = l.HandleStatus(req, userID)
	// if err != nil {
	// 	l.HandleError(req, res.Id)
	// 	fmt.Println("HandleStatus error: ", err)
	// 	return nil, err
	// }

	return res, nil
}

func (l *CreateChapterOutlineLongLogic) HandleError(req *types.CreateChapterOutlineLongReq, contentId int64) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, contentId, "chapter_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}

func (l *CreateChapterOutlineLongLogic) HandleStatus(req *types.CreateChapterOutlineLongReq, userID string) error {
	err := model.UpdateBookStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, "chapter_text")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}
