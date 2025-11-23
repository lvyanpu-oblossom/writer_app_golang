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

type AssistantHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// AI助手历史记录
func NewAssistantHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AssistantHistoryLogic {
	return &AssistantHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AssistantHistoryLogic) AssistantHistory(req *types.AssistantHistoryReq) (resp *types.AssistantHistoryResp, err error) {
	// 获取用户ID
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, fmt.Errorf("userID is empty")
	}

	// 获取历史消息
	messages, err := model.GetRecentMessagesByUserAndBookNext(l.svcCtx.DB, l.ctx, userID, req.BookID, req.PageSize, req.From)
	if err != nil {
		l.Error("Failed to get messages", logx.Field("error", err.Error()))
		return nil, err
	}

	// 构建响应
	resp = &types.AssistantHistoryResp{
		History: make([]types.AssistantMessage, 0, len(messages)),
	}

	// 如果有消息，设置下一页的起始ID
	if len(messages) > 0 {
		resp.Next = int(messages[len(messages)-1].Id)
	} else {
		resp.Next = -1
	}

	// 转换消息格式
	for i := len(messages) - 1; i >= 0; i-- {
		msg := messages[i]
		historyMsg := types.AssistantMessage{
			ID:        msg.Id,
			Role:      msg.Role,
			Content:   msg.Content,
			ModelType: msg.ModelType,
		}
		// 只有assistant角色的消息才有like字段
		if msg.Role == "assistant" {
			historyMsg.Like = msg.Likes
		}
		resp.History = append(resp.History, historyMsg)
	}

	return resp, nil
}
