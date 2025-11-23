// internal/logic/ai/aihistorylogic.go
package ai

import (
	"context"
	"fmt"
	"time"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AiHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAiHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AiHistoryLogic {
	return &AiHistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AiHistoryLogic) AiHistory(req *types.HistoryReq) (resp *types.HistoryResp, err error) {
	// Convert string bookID to int64
	bookID := req.BookID

	// Validate history type
	// if req.Type != "continuation" && req.Type != "polish" {
	// 	return nil, fmt.Errorf("invalid history type: %s", req.Type)
	// }

	// Query the database to get AI generation history for this book
	historyItems, next, err := l.svcCtx.AiContentModel.FindHistory(l.ctx, bookID, req.Type, req.Next, req.PageSize)
	if err != nil {
		l.Error("Failed to query AI history", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to query history: %w", err)
	}

	// Convert model items to API response items
	var responseItems []types.HistoryItem

	for _, item := range historyItems {
		extraContent := ""
		if item.Extra.Valid {
			extraContent = item.Extra.String
		}
		responseItems = append(responseItems, types.HistoryItem{
			ID: item.Id,
			//BookID:    item.BookId,
			ModelName: item.ModelName,
			Content:   item.Content,
			Like:      item.Like,
			CreatedAt: item.CreatedAt.Format(time.DateTime),
			UpdateAt:  item.UpdatedAt.Format(time.DateTime),
			Extra:     extraContent,
		})
	}

	return &types.HistoryResp{
		History: responseItems,
		Next:    next,
	}, nil
}
