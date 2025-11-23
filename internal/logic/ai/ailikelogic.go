// internal/logic/ai/ailikelogic.go
package ai

import (
	"context"
	"fmt"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AiLikeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAiLikeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AiLikeLogic {
	return &AiLikeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AiLikeLogic) AiLike(req *types.LikeReq) (resp *types.AIEmptyResp, err error) {
	// Convert string AI content ID to int64
	// Validate the like value (0, 1, or 2)
	if req.Like < 0 || req.Like > 2 {
		return nil, fmt.Errorf("invalid like value: %d (must be 0, 1, or 2)", req.Like)
	}

	err = l.svcCtx.AiContentModel.UpdateContentLikes(l.ctx, req.Like, req.AiContentID)
	if err != nil {
		l.Error("Failed to update AI content likes", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to update AI content likes: %w", err)
	}
	return &types.AIEmptyResp{}, nil
}
