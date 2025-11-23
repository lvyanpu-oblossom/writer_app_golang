package writer

import (
	"context"
	"fmt"
	"strconv"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取作品信息
func NewGetBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBookLogic {
	return &GetBookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetBookLogic) GetBook(req *types.GetBookReq) (resp *types.GetBookResp, err error) {
	resp = &types.GetBookResp{}

	// 获取书籍ID
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 查询书籍信息
	userID := middleware.GetUserID(l.ctx)
	book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
		return nil, err
	}
	if book == nil {
		return nil, config.ErrorBookNotFound
	}

	status := ""
	if book.Status.Valid {
		status = book.Status.String
	}

	extra := ""
	if book.Extra.Valid {
		extra = book.Extra.String
	}

	chapterOutline := ""
	if book.ChapterOut.Valid {
		chapterOutline = book.ChapterOut.String
	}

	// 处理AI超时失败
	str, err := util.CalcTimeFailedBook(l.svcCtx.DB, l.ctx, book.UpdatedAt, status, book.Id)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("CalcTimeFailed error: %v", err)
		return nil, err
	}
	if str != "" {
		status = str
	}

	// 构建响应
	resp.Book = types.BookInfo{
		BookType:       book.BookType,
		Id:             book.Id,
		Name:           book.Name,
		CreatedAt:      config.FormatTime(book.CreatedAt),
		UpdatedAt:      config.FormatTime(book.UpdatedAt),
		Status:         status,
		Extra:          extra,
		ChapterOutline: chapterOutline,
	}

	fmt.Println("req.WithChapters", req.WithChapters)

	// 不需要章节直接返回
	if !req.WithChapters {
		return resp, nil
	}

	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, int64(bookId), false)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindChaptersByBookId error: %v", err)
		return nil, err
	}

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

	resp.Book.Chapters = respChapters

	return resp, nil
}
