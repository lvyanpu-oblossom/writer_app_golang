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

type OutlineCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// AI生成篇章回调接口
func NewOutlineCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OutlineCallbackLogic {
	return &OutlineCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OutlineCallbackLogic) OutlineCallback(req *types.OutlineCallbackReq) (resp *types.OutlineCallbackRsp, err error) {
	fmt.Println("OutlineCallback...", util.JsonString(req))
	book, err := model.GetLongBook(l.svcCtx.DB, l.ctx, req.BookID)
	if err != nil {
		fmt.Println("GetLongBookExtra error: ", err)
		return nil, err
	}

	if !util.IsGenerating(book.Status) {
		return nil, errors.New("book status error")
	}

	res := &types.OutlineCallbackRsp{Success: true}

	updateOpt := &model.LongBookFields{
		BookId:         req.BookID,
		UserId:         "",
		Extra:          "", // 这里为空表示不更新
		Status:         "outline_failed",
		ChapterOutline: "",
	}

	if req.Status != "success" {
		err = model.UpdateLongBookFields(l.svcCtx.DB, l.ctx, updateOpt)
		if err != nil {
			return nil, err
		}
		return res, nil
	}

	extra := map[string]interface{}{}

	if book.Extra.Valid {
		err = json.Unmarshal([]byte(book.Extra.String), &extra)
		if err != nil {
			fmt.Println("json.Marshal error: ", err)
			return nil, err
		}
	}
	reqData := req.Data

	sqlExtra := map[string]interface{}{}
	sqlExtra["inspiration"] = extra["inspiration"]
	sqlExtra["world_setting"] = extra["world_setting"]
	sqlExtra["story_character_data"] = reqData.StoryCharacterData
	sqlExtra["story_sections"] = extra["story_sections"]
	sqlExtra["world_data"] = reqData.WorldData
	sqlExtra["engine_data"] = reqData.EngineData

	extraStr, err := json.Marshal(sqlExtra)
	if err != nil {
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	sectionOutline, err := json.Marshal(reqData.SectionOutline)
	if err != nil {
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	updateOpt.Extra = string(extraStr)
	updateOpt.ChapterOutline = string(sectionOutline)
	updateOpt.Status = "outline_editing"
	err = model.UpdateLongBookFields(l.svcCtx.DB, l.ctx, updateOpt)
	if err != nil {
		fmt.Println("UpdateLongBookFields error: ", err)
		return nil, err
	}

	{
		dataStr, err := json.Marshal(reqData)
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
				"ai_type":   "outline",
			},
		})

		if err != nil {
			fmt.Println("CalcWordCountConsume err", err)
			return nil, err
		}
	}

	return res, nil
}
