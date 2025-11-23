package writer

import (
	"context"
	"strconv"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteChapterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除章节
func NewDeleteChapterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteChapterLogic {
	return &DeleteChapterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteChapterLogic) DeleteChapter(req *types.DeleteChapterReq) (resp *types.WriterEmptyResp, err error) {
	// 获取章节ID
	chapterId, err := strconv.ParseInt(req.ChapterId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 删除章节
	err = l.svcCtx.ChapterModel.Delete(l.ctx, chapterId, req.BookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Delete chapter error: %v", err)
		return nil, err
	}

	err = l.svcCtx.BookModel.UpdateBookWordCount(l.ctx, l.svcCtx.DB, req.BookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Update book wordcount error: %v", err)
		return nil, err
	}

	// 返回空响应
	return &types.WriterEmptyResp{}, nil
}
