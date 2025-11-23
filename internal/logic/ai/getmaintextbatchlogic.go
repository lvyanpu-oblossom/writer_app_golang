package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMaintextBatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
	r      *http.Request
}

func NewGetMaintextBatchLogic(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) *GetMaintextBatchLogic {
	return &GetMaintextBatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
		r:      r,
	}
}

func (l *GetMaintextBatchLogic) GetMaintextBatch(req *types.GetMaintextBatchReq) (resp *types.GetMaintextBatchResp, err error) {
	// todo: add your logic here and delete this line
	fmt.Println("GetMaintextBatch", req)
	fmt.Println("GetMaintextBatch", req.Stories, "BookID", req.BookID)

	if req.Stories == nil || len(req.Stories) == 0 {
		l.handleErrorByText(req)
		return &types.GetMaintextBatchResp{
			Success: false,
		}, nil
	}

	book, err := l.svcCtx.BookModel.FindOneNoUser(req.BookID)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("HandleUploadMaterials FindOne error: %v", err)
		return
	}

	var extra map[string]interface{}

	if book.Extra.Valid && book.Extra.String != "" {
		err = json.Unmarshal([]byte(book.Extra.String), &extra)
		if err != nil {
			l.handleErrorByText(req)
			logx.WithContext(l.ctx).Errorf("Unmarshal error: %v", err)
			return
		}
	} else {
		l.handleErrorByText(req)
		return nil, nil
	}

	sqlStories := extra["stories"].([]interface{})

	//chapters := make([]*model.ChapterForInsert, len(req.Stories))

	chapters := []model.ChapterForInsert{}

	wordCount := int64(0)

	for index, story := range req.Stories {
		fmt.Println("story", story)
		storyContent := story
		if storyContent == "" {
			continue
		}

		autobiographyRune := []rune(storyContent)

		wordCount += int64(len(autobiographyRune))

		sqlStory := sqlStories[index].(map[string]interface{})
		tempStory := sqlStory["story"].(map[string]interface{})

		title := tempStory["title"].(string)

		chapter := model.ChapterForInsert{
			BookId:      req.BookID,
			Title:       title,
			Content:     storyContent,
			RichContent: storyContent,
			Position:    int64(index + 1),
			WordCount:   int64(len(autobiographyRune)),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		chapters = append(chapters, chapter)
		fmt.Println("chapter", chapter)
	}

	fmt.Println("chapters", chapters)

	if chapters == nil || len(chapters) == 0 {
		l.handleErrorByText(req)
		return nil, nil
	}

	err = model.InsertChapters(l.svcCtx.DB, l.ctx, chapters)
	if err != nil {
		l.handleErrorByText(req)
		logx.WithContext(l.ctx).Errorf("InsertChapters error: %v", err)
		return
	}

	ctx1, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	// 更新extra、wordCount、discount
	err = l.svcCtx.BookModel.UpdateExtraAndWordCount(ctx1, req.BookID, "{}", wordCount, int64(math.Floor(float64(wordCount)*Discount)))
	if err != nil {
		l.handleErrorByText(req)
		l.Error("Failed to update extra", logx.Field("error", err.Error()))
		return nil, err
	}

	// 计费
	modelName := ""        // TODO
	tokenCount := int64(0) // TODO
	token := l.r.Header.Get("Authorization")
	if token == "" {
		l.handleErrorByText(req)
		l.Error("Failed to get token")
		return nil, nil
	}
	fmt.Println("token => ", token)
	err = callAppbaseConsumption(token, "generate", wordCount, 0, modelName, tokenCount)

	if err != nil {
		l.handleErrorByText(req)
		l.Error("Failed to call appbase consumption", logx.Field("error", err.Error()))
		return nil, err
	}

	err = l.svcCtx.BookModel.UpdateExtra(ctx1, req.BookID, "{}", "text_generated")
	if err != nil {
		l.handleErrorByText(req)
		l.Error("Failed to update extra", logx.Field("error", err.Error()))
		return nil, err
	}

	return nil, nil
}

func (l *GetMaintextBatchLogic) handleErrorByText(req *types.GetMaintextBatchReq) {
	ctx1, cancel1 := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel1()

	err := l.svcCtx.BookModel.UpdateStatus(ctx1, req.BookID, "text_generation_failed")
	if err != nil {
		l.Error("Failed to handleErrorByText", logx.Field("error", err.Error()))
		return
	}
}
