package writer

import (
	"context"
	"strconv"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateChaptersOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 调整某作品的章节顺序
func NewUpdateChaptersOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateChaptersOrderLogic {
	return &UpdateChaptersOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateChaptersOrderLogic) UpdateChaptersOrder(req *types.UpdateChaptersOrderReq) (resp *types.WriterEmptyResp, err error) {
	// 获取书籍ID
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 更新章节顺序
	err = l.svcCtx.ChapterModel.UpdateChaptersOrder(l.ctx, bookId, req.ChapterIds)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("UpdateChaptersOrder error: %v", err)
		return nil, err
	}

	// 返回空响应
	return &types.WriterEmptyResp{}, nil
}
