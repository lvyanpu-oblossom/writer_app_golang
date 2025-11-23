package stories

import (
	"context"
	"encoding/json"
	"fmt"
	"writer_service_golang/internal/config"
	zhizhiclient "writer_service_golang/internal/lib/zhizhi_client"
	"writer_service_golang/internal/middleware"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RewriteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRewriteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RewriteLogic {
	return &RewriteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RewriteLogic) Rewrite(req *types.RewriteReq) (resp *types.RewriteResp, err error) {
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, fmt.Errorf("userID is empty")
	}
	// 1. 获取远程作品详情
	publishReq := &zhizhiclient.StoryDetailReq{
		Id: req.Id,
	}

	detail, err := l.svcCtx.ZhiZhiClient.StoryDetail(publishReq, l.ctx)
	if err != nil {
		l.Logger.Errorf("StoryDetail error: %v", err)
		return nil, err
	}
	publishRsp := detail.Data

	// 2. 预处理章节数据
	newChapters := make([]model.ChapterInput, len(publishRsp.Chapters))
	totalWordCount := int64(0)

	for i, chapter := range publishRsp.Chapters {
		content, ok := chapter["content"].(string)
		if !ok {
			l.Logger.Errorf("Invalid chapter content type for chapter %d", i+1)
			continue
		}
		title, _ := chapter["title"].(string)
		wordCount := int64(len([]rune(content))) // 使用rune计算字数

		newChapters[i] = model.ChapterInput{
			Title:       title,
			Content:     content,
			RichContent: content,
			Position:    int64(i + 1),
			WordCount:   wordCount,
		}
		totalWordCount += wordCount
	}

	// 3. 导入书籍
	importParams := model.ImportBookParams{
		Name:      publishRsp.Name + "（改写）",
		UserId:    userID,
		BookType:  "short", // 默认为短篇
		Chapters:  newChapters,
		WordCount: totalWordCount,
	}

	tags, err := json.Marshal(publishRsp.Tags)
	if err != nil {
		l.Logger.Errorf("tags json error: %v", err)
		return nil, err
	}
	// 设置标签和封面
	importParams.Tags = string(tags)
	importParams.Cover = publishRsp.Cover

	book, err := l.svcCtx.BookModel.ImportBook(l.ctx, l.svcCtx.DB, importParams)
	if err != nil {
		l.Logger.Errorf("ImportBook error: %v", err)
		return nil, err
	}

	// 4. 转换为响应格式
	resp = &types.RewriteResp{
		Book: types.BookInfo{
			Id:             book.Id,
			Name:           book.Name,
			BookType:       book.BookType,
			CreatedAt:      book.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:      book.UpdatedAt.Format("2006-01-02 15:04:05"),
			Status:         book.Status.String,
			Extra:          book.Extra.String,
			ChapterOutline: book.ChapterOut.String,
			PublishStatus:  book.PublishStatus,
			Tags:           publishRsp.Tags,
			Cover:          publishRsp.Cover,
		},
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
