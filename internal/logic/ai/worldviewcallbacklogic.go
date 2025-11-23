package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type WorldViewCallBackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWorldViewCallBackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WorldViewCallBackLogic {
	return &WorldViewCallBackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WorldViewCallBackLogic) WorldViewCallBack(req *types.WorldViewCallBackReq) (resp *types.WorldViewCallBackRsp, err error) {
	fmt.Println("WorldViewCallBack => ", req)
	if req.Data == nil || req.Status != "success" {
		l.HandleError(req, "")
		return nil, errors.New("callback error")
	}

	book, err := model.GetLongBook(l.svcCtx.DB, l.ctx, req.BookID)
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("GetLongBookExtra error: ", err)
		return nil, err
	}

	if !util.IsGenerating(book.Status) {
		return nil, errors.New("book status error")
	}

	extra := map[string]interface{}{}

	if book.Extra.Valid {
		err = json.Unmarshal([]byte(book.Extra.String), &extra)
		if err != nil {
			l.HandleError(req, "")
			fmt.Println("book.Extra error: ", err)
			return nil, err
		}
	}

	sqlExtra := map[string]interface{}{}
	sqlExtra["inspiration"] = extra["inspiration"].(string)
	sqlExtra["world_setting"] = req.Data["world_setting"].(string)

	extraStr, err := json.Marshal(sqlExtra)
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	err = model.UpdateExtraAndStatus(l.svcCtx.DB, l.ctx, "", req.BookID, string(extraStr), "worldview_editing")
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return nil, err
	}

	{
		dataStrLen := len([]rune(req.Data["world_setting"].(string)))

		err = l.svcCtx.AppbaseClient.CalcWordCountConsume(l.ctx, map[string]interface{}{
			"quantity": dataStrLen,
			"extra": map[string]interface{}{
				"book_id":   req.BookID,
				"book_type": "long",
				"ai_type":   "worldview",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return nil, err
		}
	}

	return resp, nil
}

func (l *WorldViewCallBackLogic) HandleError(req *types.WorldViewCallBackReq, userID string) {
	err := model.UpdateBookStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, "worldview_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}
