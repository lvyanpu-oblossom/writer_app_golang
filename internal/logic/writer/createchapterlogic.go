package writer

import (
	"context"
	"database/sql"
	"strconv"
	"unicode/utf8"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateChapterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建章节
func NewCreateChapterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateChapterLogic {
	return &CreateChapterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateChapterLogic) CreateChapter(req *types.CreateChapterReq) (resp *types.WriterEmptyResp, err error) {
	// 获取书籍ID
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 查询书籍是否存在
	userID := middleware.GetUserID(l.ctx)
	book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
		return nil, err
	}

	if book == nil {
		return nil, config.ErrorBookNotFound
	}

	// 创建新章节
	title := req.Title
	if title == "" {
		title = "新章节"
	}

	wordCount := 0
	if req.Content != "" {
		// calc chinese and english word count
		wordCount = calcWordCount(req.Content)
	}

	chapter := &model.Chapter{
		BookId: bookId,
		Title:  title,
		Content: sql.NullString{
			String: req.Content,
			Valid:  req.Content != "",
		},
		WordCount: int64(wordCount),
	}

	// 插入数据库
	_, err = l.svcCtx.ChapterModel.Insert(l.ctx, chapter)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Insert chapter error: %v", err)
		return nil, err
	}

	err = l.svcCtx.BookModel.UpdateBookWordCount(l.ctx, l.svcCtx.DB, bookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Update book wordcount error: %v", err)
		return nil, err
	}

	// 返回空响应
	return &types.WriterEmptyResp{}, nil
}

func calcWordCount(content string) int {
	// // Calculate Chinese word count
	// chineseRegex := regexp.MustCompile("[\u4e00-\u9fa5]")
	// chineseCount := len(chineseRegex.FindAllString(content, -1))

	// // Calculate English word count
	// englishWords := strings.Fields(content)
	// englishCount := len(englishWords)

	// // Total word count
	// return chineseCount + englishCount
	return utf8.RuneCountInString(content)
}
