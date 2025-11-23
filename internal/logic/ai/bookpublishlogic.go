package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"writer_service_golang/internal/config"
	zhizhiclient "writer_service_golang/internal/lib/zhizhi_client"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BookPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 小说发布
func NewBookPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BookPublishLogic {
	return &BookPublishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BookPublishLogic) BookPublish(req *types.BookPublishReq) (resp *types.BookPublishRsp, err error) {
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, fmt.Errorf("userID is empty")
	}

	book, err := model.GetLongBookExtra(l.svcCtx.DB, l.ctx, userID, req.BookID)
	if err != nil {
		fmt.Println("GetLongBookExtra error: ", err)
		return nil, err
	}

	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, req.BookID, true)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindChaptersByBookId error: %v", err)
		return nil, err
	}

	respChapters := []zhizhiclient.Chapter{}
	contentCount := 0
	for _, chapter := range chapters {
		content := chapter.Content.String
		contentCount += len([]rune(chapter.Content.String))
		respChapters = append(respChapters, zhizhiclient.Chapter{
			Title:   chapter.Title,
			Content: content,
		})
	}
	if contentCount < 3000 {
		return nil, config.ErrorBookWordLess3000
	}

	if contentCount > 40000 {
		return nil, config.ErrorBookWordMore40000
	}

	publishReq := &zhizhiclient.PublishStoriesReq{
		BookType:          req.BookType,
		OriginBookID:      book.Id,
		Name:              req.Name,
		Author:            middleware.GetUserName(l.ctx),
		AuthorID:          userID,
		Chapters:          respChapters,
		Tags:              req.Tags,
		Cover:             req.Cover,
		PublishChangeType: req.PublishChangeType,
		PublishChangeDesc: req.PublishChangeDesc,
	}
	publishRsp, err := l.svcCtx.ZhiZhiClient.PublishStories(publishReq, l.ctx)
	if err != nil {
		return nil, err
	}
	// 处理特定的业务错误
	if publishRsp.Type != "" {
		switch publishRsp.Type {
		case "book_is_auditing":
			return nil, config.ErrorBookIsAuditing
		case "book_name_repeat":
			return nil, config.ErrorBookNameRepeat
		default:
			// 其他未知错误类型，返回通用错误
			return nil, config.NewCodeError(http.StatusBadRequest, publishRsp.Type)
		}
	}
	// 修改book表数据 name tags cover pubish_status=under_review
	update := &model.BookPublishUpdate{
		Name:          req.Name,
		Cover:         sql.NullString{String: req.Cover, Valid: true},
		PublishStatus: "under_review",
	}
	if req.Tags != nil {
		tagsJSON, err := json.Marshal(req.Tags)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("Marshal tags error: %v", err)
			return nil, err
		}
		update.Tags = sql.NullString{
			String: string(tagsJSON),
			Valid:  true,
		}
	}

	err = l.svcCtx.BookModel.UpdateBookPublish(l.ctx, l.svcCtx.DB, req.BookID, update)
	if err != nil {
		return nil, fmt.Errorf("update book publish info error: %w", err)
	}

	return &types.BookPublishRsp{}, nil
}
