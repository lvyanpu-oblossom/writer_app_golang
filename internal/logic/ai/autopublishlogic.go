package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"writer_service_golang/internal/config"
	zhizhiclient "writer_service_golang/internal/lib/zhizhi_client"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AutoPublishLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAutoPublishLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AutoPublishLogic {
	return &AutoPublishLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AutoPublishLogic) AutoPublish(req *types.AutoPublishReq) (resp *types.AutoPublishRsp, err error) {
	// todo: add your logic here and delete this line
	if req.AutoKey == "" || req.AutoKey != "5dbce40f-7f86-4f40-a36f-6e" {
		return nil, errors.New("auto_key is invalid")
	}
	book, err := model.GetBookByName(l.svcCtx.DB, l.ctx, req.BookName)
	if err != nil {
		fmt.Println("GetBookByName error: ", err)
		return nil, err
	}

	if book == nil {
		return nil, errors.New("book not found")
	}

	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, book.Id, true)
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

	publishReq := &zhizhiclient.PublishStoriesReq{
		BookType:     book.BookType,
		OriginBookID: book.Id,
		Name:         book.Name,
		Author:       "",
		AuthorID:     strconv.FormatInt(book.UserId, 10),
		Chapters:     respChapters,
		Tags:         req.Tags,
		Cover:        "",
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
	return &types.AutoPublishRsp{
		OriginBookId: int64(publishReq.OriginBookID),
	}, nil
}
