package ai

import (
	"context"
	"fmt"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InspirationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// AI生成灵感
func NewInspirationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InspirationLogic {
	return &InspirationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InspirationLogic) Inspiration(req *types.InspirationReq) (resp *types.InspirationResp, err error) {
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

	_, err = model.GetLongBookExtra(l.svcCtx.DB, l.ctx, userID, req.BookID)
	if err != nil {
		fmt.Println("GetLongBookExtra error: ", err)
		return nil, err
	}
	inspiration := new(model.Inspiration)
	result, err := inspiration.Random(l.ctx, l.svcCtx.DB)
	if err != nil {
		fmt.Println("get random inspiration failed: ", err)
		return nil, err
	}

	return &types.InspirationResp{Inspiration: result.Content}, nil
}
