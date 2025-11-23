package writer

import (
	"context"
	"strconv"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetChapterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询章节信息
func NewGetChapterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChapterLogic {
	return &GetChapterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetChapterLogic) GetChapter(req *types.GetChapterReq) (resp *types.GetChapterResp, err error) {
	// 获取章节ID
	chapterId, err := strconv.ParseInt(req.ChapterId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 查询章节信息
	chapter, err := l.svcCtx.ChapterModel.FindOne(l.ctx, chapterId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
		return nil, err
	}
	if chapter == nil {
		return nil, config.ErrorChapterNotFound
	}

	content := ""
	if chapter.Content.Valid {
		content = chapter.Content.String
	}

	richContent := ""
	if chapter.RichContent.Valid {
		richContent = chapter.RichContent.String
	}

	// 构建响应
	resp = &types.GetChapterResp{
		Chapter: types.ChapterInfo{
			Id:          chapter.Id,
			BookId:      chapter.BookId,
			Title:       chapter.Title,
			Content:     content,
			Order:       chapter.Position,
			WordCount:   chapter.WordCount,
			RichContent: richContent,
			CreatedAt:   config.FormatTime(chapter.CreatedAt),
			UpdatedAt:   config.FormatTime(chapter.UpdatedAt),
		},
	}

	return resp, nil
}
