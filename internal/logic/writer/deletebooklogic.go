package writer

import (
	"context"
	"strconv"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteBookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除作品
func NewDeleteBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteBookLogic {
	return &DeleteBookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteBookLogic) DeleteBook(req *types.DeleteBookReq) (resp *types.WriterEmptyResp, err error) {
	// 获取书籍ID
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 删除书籍
	err = l.svcCtx.BookModel.Delete(l.ctx, bookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Delete book error: %v", err)
		return nil, err
	}

	// 返回空响应
	return &types.WriterEmptyResp{}, nil
}
