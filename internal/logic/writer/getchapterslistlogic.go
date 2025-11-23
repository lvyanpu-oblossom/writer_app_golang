package writer

import (
	"context"
	"strconv"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetChaptersListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取某作品的章节列表
func NewGetChaptersListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChaptersListLogic {
	return &GetChaptersListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetChaptersListLogic) GetChaptersList(req *types.ChaptersListReq) (resp *types.ChaptersListResp, err error) {
	// todo: add your logic here and delete this line
	bookId, err := strconv.Atoi(req.BookId)
	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, int64(bookId), req.WithContent)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindChaptersByBookId error: %v", err)
		return nil, err
	}

	resp = &types.ChaptersListResp{}

	var respChapters = make([]types.ChapterInfo, 0, len(chapters))
	for _, chapter := range chapters {
		respChapters = append(respChapters, types.ChapterInfo{
			Id:        chapter.Id,
			BookId:    chapter.BookId,
			Title:     chapter.Title,
			Order:     chapter.Position,
			WordCount: chapter.WordCount,
			CreatedAt: config.FormatTime(chapter.CreatedAt),
			UpdatedAt: config.FormatTime(chapter.UpdatedAt),
		})
	}
	resp.Chapters = respChapters

	return resp, nil
}
