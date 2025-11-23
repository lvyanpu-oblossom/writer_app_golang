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

type CreateTextLongCallBackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTextLongCallBackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTextLongCallBackLogic {
	return &CreateTextLongCallBackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateTextLongCallBackLogic) CreateTextLongCallBack(req *types.CreateTextLongCallBackReq) (resp *types.CreateTextLongCallBackReq, err error) {
	fmt.Println("CreateTextLongCallBack req: ", req)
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

	response := map[string]interface{}{}
	if currContent != nil && currContent.Response != nil {
		err = json.Unmarshal(currContent.Response, &response)
		if err != nil {
			fmt.Println("ai_content.Response error: ", err)
			return nil, err
		}
	}

	response["content"] = req.Data

	responseBytes, err := json.Marshal(response)
	if err != nil {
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
		Status:   "text_editing",
	}
	err = model.UpdateLongAIContentFields(l.svcCtx.DB, l.ctx, updateData)
	if err != nil {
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
				"ai_type":   "main_text",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return nil, err
		}
	}

	return resp, nil
}

func (l *CreateTextLongCallBackLogic) HandleError(req *types.CreateTextLongCallBackReq) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, req.ContentID, "text_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}

func (l *CreateTextLongCallBackLogic) HandleStatus(req *types.CreateTextLongCallBackReq, status string) {
	err := model.UpdateStatus(l.svcCtx.DB, l.ctx, req.ContentID, status)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}
