package writer

import (
	"context"
	"github.com/zeromicro/go-zero/core/logx"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

type UpdateBookPublishStatusLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新作品状态
func NewUpdateBookPublishStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBookPublishStatusLogic {
	return &UpdateBookPublishStatusLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateBookPublishStatusLogic) UpdateBookPublishStatus(req *types.UpdateBookPublishStatusReq) (resp *types.WriterEmptyResp, err error) {

	book, err := l.svcCtx.BookModel.FindOneNoUser(req.BookId)
	if err != nil {
		return nil, err
	}
	err = l.svcCtx.BookModel.UpdateBookPublishStatusAndComments(l.ctx, l.svcCtx.DB, book.Id, req.PublishStatus, req.Comments)
	if err != nil {
		return nil, err
	}

	return &types.WriterEmptyResp{}, nil
}
