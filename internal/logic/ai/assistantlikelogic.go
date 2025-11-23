package ai

import (
	"context"
	"fmt"

	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AssistantLikeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 点赞/点踩AI生成内容
func NewAssistantLikeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AssistantLikeLogic {
	return &AssistantLikeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AssistantLikeLogic) AssistantLike(req *types.AssistantLikeReq) (resp *types.AIEmptyResp, err error) {
	// 获取用户ID
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, fmt.Errorf("userID is empty")
	}

	// 获取消息
	msg, err := model.GetMessageById(l.svcCtx.DB, l.ctx, req.ID)
	if err != nil {
		l.Error("Failed to get message", logx.Field("error", err.Error()))
		return nil, err
	}
	if msg == nil {
		return nil, fmt.Errorf("message not found")
	}

	// 验证消息所属用户
	if msg.UserId != userID {
		return nil, fmt.Errorf("unauthorized")
	}

	// 验证消息角色
	if msg.Role != "assistant" {
		return nil, fmt.Errorf("can only like/dislike assistant messages")
	}

	// 更新点赞状态
	err = model.UpdateMessageLikes(l.svcCtx.DB, l.ctx, req.ID, req.Like)
	if err != nil {
		l.Error("Failed to update message likes", logx.Field("error", err.Error()))
		return nil, err
	}

	return &types.AIEmptyResp{}, nil
}
