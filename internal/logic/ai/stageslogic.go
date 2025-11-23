package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/lib/ai_client"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/util"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type StagesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 生成故事阶段
func NewStagesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StagesLogic {
	return &StagesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StagesLogic) Stages(req *types.StagesReq) (resp *types.StagesRsp, err error) {
	res := &types.StagesRsp{}
	res.StorySections = []string{
		"第一阶段",
		"第二阶段",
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

	if req.Debug {
		l.HandleError(req, userID)
		return res, nil
	}
	// temp CallBACK

	// 调用ai接口生成故事阶段
	aiReq := &ai_client.GenerateSectionsRequest{WorldSetting: req.WorldSetting, CallbackUrl: fmt.Sprintf("%s/writer/book/%d/ai/stages/callback", l.svcCtx.Config.WriterService.URL, req.BookID)}
	aiRes, err := l.svcCtx.AiClient.GenerateSections(aiReq, l.ctx)
	if err != nil {
		l.HandleError(req, userID)
		fmt.Println("GenerateSectionsRequest error: ", err)
		return nil, err
	}

	util.PrintJson(aiRes)
	res.StorySections = aiRes.StorySections

	sqlExtra := map[string]interface{}{}
	sqlExtra["inspiration"] = extra["inspiration"]
	sqlExtra["world_setting"] = req.WorldSetting
	//sqlExtra["story_sections"] = res.StorySections

	extraStr, err := json.Marshal(sqlExtra)
	if err != nil {
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	err = model.UpdateExtraAndStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, string(extraStr), "stage_generating")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return nil, err
	}

	return res, nil
}

func (l *StagesLogic) HandleError(req *types.StagesReq, userID string) {
	err := model.UpdateBookStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, "stage_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}
