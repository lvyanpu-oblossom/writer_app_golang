package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateChapterOutlineLongCallBackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateChapterOutlineLongCallBackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateChapterOutlineLongCallBackLogic {
	return &CreateChapterOutlineLongCallBackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateChapterOutlineLongCallBackLogic) CreateChapterOutlineLongCallBack(req *types.CreateChapterOutlineLongCallBackReq) (resp *types.CreateChapterOutlineLongCallBackRsp, err error) {
	fmt.Println("CreateChapterOutlineLong req: ", req)
	if req.Data == nil || req.Status != "success" {
		l.HandleError(req)
		return nil, errors.New("callback error")
	}

	currContent, err := model.GetLongAIContentById(l.svcCtx.DB, l.ctx, 0, req.ContentID)
	if err != nil {
		l.HandleError(req)
		fmt.Println("GetLongAIContentByNumber error: ", err)
		return nil, err
	}

	if currContent == nil || !util.IsGenerating(sql.NullString{String: currContent.Status, Valid: true}) {
		fmt.Println("currContent is nil or not generating")
		return nil, errors.New("book status error")
	}

	response := map[string]interface{}{
		"chapter": req.Data,
	}

	responseBytes, err := json.Marshal(response)
	if err != nil {
		l.HandleError(req)
		fmt.Println("Marshal response error: ", err)
		return nil, err
	}

	// 保存章纲到ai_content表
	updateData := &model.LongAIContentFields{
		Id:       req.ContentID,
		BookId:   0,
		Likes:    0,
		Type:     "",
		Response: json.RawMessage(responseBytes),
		Extra:    "",
		Status:   "chapter_editing",
	}

	err = model.UpdateLongAIContentFields(l.svcCtx.DB, l.ctx, updateData)
	if err != nil {
		l.HandleError(req)
		fmt.Println("UpdateLongAIContentFields error: ", err)
		return nil, err
	}

	{
		dataStr, err := json.Marshal(req.Data)
		if err != nil {
			fmt.Println("json.Marshal error: ", err)
			return nil, err
		}
		dataStrLen := len([]rune(string(dataStr)))

		err = l.svcCtx.AppbaseClient.CalcWordCountConsume(l.ctx, map[string]interface{}{
			"quantity": dataStrLen,
			"extra": map[string]interface{}{
				"id":        req.ContentID,
				"book_type": "long",
				"ai_type":   "chapter_outline",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return nil, err
		}
	}

	return resp, nil
}

func (l *CreateChapterOutlineLongCallBackLogic) HandleError(req *types.CreateChapterOutlineLongCallBackReq) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, req.ContentID, "chapter_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}

func (l *CreateChapterOutlineLongCallBackLogic) HandleStatus(req *types.CreateChapterOutlineLongCallBackReq, status string) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, req.ContentID, status)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}
