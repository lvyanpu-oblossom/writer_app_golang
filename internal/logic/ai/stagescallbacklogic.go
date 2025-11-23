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

type StagesCallBackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStagesCallBackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StagesCallBackLogic {
	return &StagesCallBackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StagesCallBackLogic) StagesCallBack(req *types.StagesCallBackReq) (resp *types.StagesCallBackRsp, err error) {
	fmt.Println("StagesCallBack req: ", req)
	if req.Data == nil || req.Status != "success" {
		l.HandleError(req, "")
		return nil, errors.New("callback error")
	}

	book, err := model.GetLongBook(l.svcCtx.DB, l.ctx, req.BookID)
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("GetLongBook error: ", err)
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

	sqlExtra1 := map[string]interface{}{}
	sqlExtra1["inspiration"] = extra["inspiration"]
	sqlExtra1["world_setting"] = extra["world_setting"]

	extraStr1, err := json.Marshal(sqlExtra1)
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	err = model.UpdateExtraAndStatus(l.svcCtx.DB, l.ctx, "", req.BookID, string(extraStr1), "stage_generating")
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return nil, err
	}

	sqlExtra := map[string]interface{}{}
	sqlExtra["inspiration"] = extra["inspiration"]
	sqlExtra["world_setting"] = extra["world_setting"]
	sqlExtra["story_sections"] = req.Data["story_sections"].([]interface{})

	extraStr, err := json.Marshal(sqlExtra)
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	err = model.UpdateExtraAndStatus(l.svcCtx.DB, l.ctx, "", req.BookID, string(extraStr), "stage_editing")
	if err != nil {
		l.HandleError(req, "")
		fmt.Println("UpdateExtraAndStatus error: ", err)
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
				"book_id":   req.BookID,
				"book_type": "long",
				"ai_type":   "stages",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return nil, err
		}
	}

	return resp, nil
}

func (l *StagesCallBackLogic) HandleError(req *types.StagesCallBackReq, userID string) {
	err := model.UpdateBookStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, "stage_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}
