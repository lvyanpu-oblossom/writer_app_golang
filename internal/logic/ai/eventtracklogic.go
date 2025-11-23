package ai

import (
	"context"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EventTrackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 事件埋点
func NewEventTrackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EventTrackLogic {
	return &EventTrackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EventTrackLogic) EventTrack(req *types.EventTrackReq) (resp *types.EventTrackResp, err error) {
	// todo: add your logic here and delete this line
	err = model.UpdateAIContent(l.ctx, l.svcCtx.DB, req.AiContentID, req.Extra)
	if err != nil {
		l.Error("Failed to update extra", logx.Field("error", err.Error()))
		return nil, err
	}

	return &types.EventTrackResp{
		Success: true,
	}, nil
}
