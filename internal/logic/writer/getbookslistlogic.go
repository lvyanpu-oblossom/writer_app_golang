package writer

import (
	"context"
	"encoding/json"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBooksListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取所有作品列表
func NewGetBooksListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBooksListLogic {
	return &GetBooksListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetBooksListLogic) GetBooksList(req *types.BooksListReq) (resp *types.BooksListResp, err error) {
	userId := middleware.GetUserID(l.ctx)

	// 查询分页数据
	total, books, next, err := l.svcCtx.BookModel.FindPageBooks(l.ctx, userId, req.Next, req.PageSize, req.Type, req.Page, req.PublishStatus)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindPageBooks error: %v", err)
		return nil, err
	}

	// 查询不同状态的书籍数量
	unpublishedCount, publishedCount, totalCount, err := l.svcCtx.BookModel.GetBookStatusCounts(l.ctx, l.svcCtx.DB, userId, req.Type)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("GetBookStatusCounts error: %v", err)
		// 即使获取数量失败，也继续返回书籍列表
	}

	// 构建响应
	resp = &types.BooksListResp{
		Next:             next,
		Total:            total,
		UnpublishedCount: unpublishedCount,
		PublishedCount:   publishedCount,
		TotalCount:       totalCount,
	}

	// 转换数据格式
	resp.Books = make([]types.BookInfo, 0, len(books))
	for _, book := range books {
		desc := ""
		if book.Description.Valid {
			desc = book.Description.String
		}

		extra := ""
		if book.Extra.Valid {
			extra = book.Extra.String
		}

		status := ""
		if book.Status.Valid {
			status = book.Status.String
		}

		cover := ""
		if book.Cover.Valid {
			cover = book.Cover.String
		}

		comments := ""
		if book.Comments.Valid {
			comments = book.Comments.String
		}

		tags := []string{}
		if book.Tags.Valid {
			if err := json.Unmarshal([]byte(book.Tags.String), &tags); err != nil {
				logx.WithContext(l.ctx).Errorf("book.Tags json error: %v", err)
				return nil, err
			}
		}

		resp.Books = append(resp.Books, types.BookInfo{
			Id:            book.Id,
			Name:          book.Name,
			BookType:      book.BookType,
			CreatedAt:     config.FormatTime(book.CreatedAt),
			UpdatedAt:     config.FormatTime(book.UpdatedAt),
			Description:   desc,
			Status:        status,
			Extra:         extra,
			PublishStatus: book.PublishStatus,
			Cover:         cover,
			Tags:          tags,
			WordCount:     book.WordCount,
			Comments:      comments,
		})
	}

	return resp, nil
}
