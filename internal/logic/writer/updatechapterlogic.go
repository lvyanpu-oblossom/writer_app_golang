package writer

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateChapterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改章节的标题或正文
func NewUpdateChapterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateChapterLogic {
	return &UpdateChapterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateChapterLogic) UpdateChapter(req *types.UpdateChapterReq) (resp *types.UpdateChapterResp, err error) {
	// 获取章节ID
	chapterId, err := strconv.ParseInt(req.ChapterId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 查询章节是否存在
	chapter, err := l.svcCtx.ChapterModel.FindOne(l.ctx, chapterId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
		return nil, err
	}
	if chapter == nil {
		return nil, config.ErrorChapterNotFound
	}

	// 更新章节信息
	if req.Title != "" {
		chapter.Title = req.Title
	}

	if req.Content != nil {
		chapter.Content = sql.NullString{
			String: *req.Content,
			Valid:  true,
		}

		wordCount := calcWordCount(*req.Content)
		chapter.WordCount = int64(wordCount)
	}

	fmt.Println(req.Content, chapter.WordCount, "content")

	if req.RichContent != nil {
		chapter.RichContent = sql.NullString{
			String: *req.RichContent,
			Valid:  true,
		}
	}

	// 更新数据库
	err = l.svcCtx.ChapterModel.Update(l.ctx, chapter)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Update chapter error: %v", err)
		return nil, err
	}

	err = l.svcCtx.BookModel.UpdateBookWordCount(l.ctx, l.svcCtx.DB, chapter.BookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Update book wordcount error: %v", err)
		return nil, err
	}

	// 返回空响应
	return &types.UpdateChapterResp{
		UpdatedAt: config.FormatTime(time.Now()),
	}, nil
}
