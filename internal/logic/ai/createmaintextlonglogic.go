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
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateMaintextLongLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 生成正文Long
func NewCreateMaintextLongLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMaintextLongLogic {
	return &CreateMaintextLongLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateMaintextLongLogic) CreateMaintextLong(req *types.CreateMaintextLongReq) (resp *types.CreateMaintextLongResp, err error) {
	res := &types.CreateMaintextLongResp{}
	if req.Debug {
		res.Content = "章纲内容"
		res.ID = 1
		return res, nil
	}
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
	if req.Number > 0 {
		number = int(req.Number)
	}
	currContent, err := model.GetLongAIContentByNumber(l.svcCtx.DB, l.ctx, req.BookID, number)
	if err != nil || currContent == nil {
		fmt.Println("GetLongAIContentByNumber error: ", err)
		return nil, err
	}

	curTempRes := map[string]interface{}{}
	err = json.Unmarshal(currContent.Response, &curTempRes)
	if err != nil {
		fmt.Println("Unmarshal curTempRes error: ", err)
		return nil, err
	}
	if curTempRes == nil {
		fmt.Println("curTempRes is nil")
		return nil, fmt.Errorf("curTempRes is nil")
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
		// preContent.Response
		tempRes := map[string]interface{}{}
		err = json.Unmarshal(preContent.Response, &tempRes)
		if err != nil {
			fmt.Println("tempRes error: ", err)
			return nil, err
		}
		// 处理 content 字段的类型转换
		if contentData, exists := curTempRes["chapter"]; exists {
			// 如果 contentData 是 map 类型，直接赋值
			if contentMap, ok := contentData.(map[string]interface{}); ok {
				aiReq = contentMap
				err = nil
			} else {
				err = fmt.Errorf("content field not found")
				return nil, err
			}
		} else {
			err = fmt.Errorf("content field not found")
			return nil, err
		}

		// 取上一章的响应，当前章的正文
		if contentDataChapter, exists := tempRes["content"]; exists {
			// 如果 contentData 是 map 类型，直接赋值
			if contentMap, ok := contentDataChapter.(map[string]interface{}); ok {
				fmt.Println("contentDataChapter", contentDataChapter)
				tempContentData := contentMap["content_data"].(map[string]interface{})

				realContent := l.GetContentByChapterNumber(req)
				fmt.Println("realContent", realContent)
				if realContent != "" {
					tempContentData["content"] = realContent
				}
				aiReq["content_data"] = tempContentData
				err = nil
			} else {
				err = fmt.Errorf("content field not found")
				return nil, err
			}
		} else {
			err = fmt.Errorf("content field not found")
			return nil, err
		}
	} else {
		aiReq = curTempRes["chapter"].(map[string]interface{})
	}

	aiReq["callback_url"] = fmt.Sprintf("%s/writer/book/%d/ai/main_text/callback", l.svcCtx.Config.WriterService.URL, currContent.Id)
	util.PrintJson(aiReq)
	// 调用ai接口生成正文
	_, err = l.svcCtx.AiClient.GenerateChapterContent(aiReq, l.ctx)
	if err != nil {
		l.HandleError(req, currContent.Id)
		fmt.Println("GenerateChapterOutline error: ", err)
		return nil, err
	}

	// 构建response和request
	request := map[string]interface{}{}
	if currContent != nil && currContent.Request != nil {
		err = json.Unmarshal(currContent.Request, &request)
		if err != nil {
			l.HandleError(req, currContent.Id)
			fmt.Println("ai_content.Request error: ", err)
			return nil, err
		}
	}
	request["content"] = aiReq

	// 将map转换为json.RawMessage
	requestBytes, err := json.Marshal(request)
	if err != nil {
		l.HandleError(req, currContent.Id)
		fmt.Println("Marshal request error: ", err)
		return nil, err
	}

	// 保存章纲到ai_content表
	updateData := &model.LongAIContentFields{
		Id:            currContent.Id,
		BookId:        book.Id,
		Likes:         0,
		ParentInputId: number,
		Type:          "",
		Request:       json.RawMessage(requestBytes),
		Extra:         "",
		Status:        "text_generating",
	}

	res.Status = "text_generating"

	err = model.UpdateLongAIContentFields(l.svcCtx.DB, l.ctx, updateData)
	if err != nil {
		l.HandleError(req, currContent.Id)
		fmt.Println("UpdateLongAIContentFields error: ", err)
		return nil, err
	}

	return res, nil
}

func (l *CreateMaintextLongLogic) HandleError(req *types.CreateMaintextLongReq, contentId int64) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, contentId, "text_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}

func (l *CreateMaintextLongLogic) HandleStatus(req *types.CreateMaintextLongReq, contentId int64, status string) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, contentId, status)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}

func (l *CreateMaintextLongLogic) GetContentByChapterNumber(req *types.CreateMaintextLongReq) string {
	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, req.BookID, true)
	if err != nil || len(chapters) == 0 {
		fmt.Println("FindChaptersByBookId error: ", err)
		return ""
	}

	if int(req.Number)-2 >= len(chapters) || chapters[req.Number-2] == nil || !chapters[req.Number-2].Content.Valid || len(chapters[req.Number-2].Content.String) == 0 {
		return ""
	}

	return chapters[req.Number-2].Content.String
}
