package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/lib/ai_client"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type WorldViewLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 生成世界观
func NewWorldViewLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WorldViewLogic {
	return &WorldViewLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *WorldViewLogic) WorldView(req *types.WorldViewReq) (resp *types.WorldViewRsp, err error) {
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

	res := &types.WorldViewRsp{}

	if req.Debug {
		res.WorldSetting = "故事背景：硬核科幻、废土生存、星际阴谋"
		return res, nil
	}

	book, err := model.GetLongBookExtra(l.svcCtx.DB, l.ctx, userID, req.BookID)
	if err != nil {
		fmt.Println("GetLongBookExtra error: ", err)
		return nil, err
	}

	// 调用ai接口生成世界观
	aiReq := &ai_client.GenerateWorldSettingsRequest{Query: req.Query, CallbackUrl: fmt.Sprintf("%s/writer/book/%d/ai/world_view/callback", l.svcCtx.Config.WriterService.URL, req.BookID)}
	_, err = l.svcCtx.AiClient.GenerateWorldSettings(aiReq, l.ctx)
	if err != nil {
		fmt.Println("GenerateWorldSettingsRequest error: ", err)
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

	sqlExtra := map[string]interface{}{}
	sqlExtra["inspiration"] = req.Query

	extraStr, err := json.Marshal(sqlExtra)
	if err != nil {
		fmt.Println("json.Marshal error: ", err)
		return nil, err
	}

	err = model.UpdateExtraAndStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, string(extraStr), "worldview_generating")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return nil, err
	}
	return res, nil
}

func (l *WorldViewLogic) HandleError(req *types.WorldViewReq, userID string) {
	err := model.UpdateBookStatus(l.svcCtx.DB, l.ctx, userID, req.BookID, "worldview_failed")
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return
	}
}
