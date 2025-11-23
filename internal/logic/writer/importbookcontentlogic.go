package writer

import (
	"context"
	"fmt"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ImportBookContentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 导入作品
func NewImportBookContentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ImportBookContentLogic {
	return &ImportBookContentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ImportBookContentLogic) ImportBookContent(req *types.ImportBookContentReq) (resp *types.ImportBookContentResp, err error) {
	// 获取当前用户ID
	userID := middleware.GetUserID(l.ctx)

	// 将内容转换为rune数组，正确计算字数
	runes := []rune(req.Content)
	totalRunes := len(runes)
	chunkSize := 40000 // 4万字一章

	// 计算章节数量
	chapterCount := (totalRunes + chunkSize - 1) / chunkSize // 向上取整

	// 创建章节数据
	newChapters := make([]model.ChapterInput, 0, chapterCount)
	for i := 0; i < chapterCount; i++ {
		start := i * chunkSize
		end := (i + 1) * chunkSize
		if end > totalRunes {
			end = totalRunes
		}

		chapterContent := string(runes[start:end])
		chapterWordCount := len(runes[start:end])

		newChapters = append(newChapters, model.ChapterInput{
			Title:       fmt.Sprintf("第%d章", i+1),
			Content:     chapterContent,
			RichContent: chapterContent,
			Position:    int64(i + 1),
			WordCount:   int64(chapterWordCount),
		})
	}

	// 导入书籍参数
	params := model.ImportBookParams{
		Name:      req.Name,
		UserId:    userID,
		BookType:  "short", // 默认为短篇
		Chapters:  newChapters,
		WordCount: int64(totalRunes),
	}

	// 调用导入书籍方法
	book, err := l.svcCtx.BookModel.ImportBook(l.ctx, l.svcCtx.DB, params)
	if err != nil {
		l.Logger.Errorf("导入书籍失败: %v", err)
		return nil, fmt.Errorf("导入书籍失败: %w", err)
	}

	resp = &types.ImportBookContentResp{}

	resp.Book = types.BookInfo{
		BookType:       book.BookType,
		Id:             book.Id,
		Name:           book.Name,
		CreatedAt:      config.FormatTime(book.CreatedAt),
		UpdatedAt:      config.FormatTime(book.UpdatedAt),
		Status:         book.Status.String,
		Extra:          book.Extra.String,
		ChapterOutline: book.ChapterOut.String,
	}

	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, book.Id, false)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindChaptersByBookId error: %v", err)
		return nil, err
	}

	var respChapters = make([]types.ChapterInfo, 0, len(chapters))
	for _, chapter := range chapters {
		respChapters = append(respChapters, types.ChapterInfo{
			Id:          chapter.Id,
			BookId:      chapter.BookId,
			Title:       chapter.Title,
			Content:     chapter.Content.String,
			RichContent: chapter.RichContent.String,
			Order:       chapter.Position,
			WordCount:   chapter.WordCount,
			CreatedAt:   config.FormatTime(chapter.CreatedAt),
			UpdatedAt:   config.FormatTime(chapter.UpdatedAt),
		})
	}

	resp.Book.Chapters = respChapters

	return resp, nil
}
