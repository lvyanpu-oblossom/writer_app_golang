package ai

import (
	"context"
	"encoding/json"
	"fmt"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetChapterTextLongLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取章纲正文
func NewGetChapterTextLongLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetChapterTextLongLogic {
	return &GetChapterTextLongLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetChapterTextLongLogic) GetChapterTextLong(req *types.GetChapterTextLongReq) (resp *types.GetChapterTextLongResp, err error) {
	res := &types.GetChapterTextLongResp{}
	if req.Debug {
		l := []types.ChapterTextInfo{
			{
				ID:      "1",
				Chapter: "第一章 初入修仙界",
				Text:    "李逍遥站在山巅，望着远处云雾缭绕的仙山。他刚刚通过了入门考核，成为了青云门的外门弟子。微风拂面，带来了淡淡的灵药香气，这里的一切都让他感到新奇。他知道，自己的修仙之路才刚刚开始。",
				Like:    0,
			},
			{
				ID:      "2",
				Chapter: "第二章 灵力初醒",
				Text:    "在师傅的指导下，李逍遥开始尝试感受体内的灵力。起初只是微弱的波动，但随着不断的练习，他逐渐能够操控这股神秘的力量。当第一缕灵力在经脉中流转时，他终于明白了什么是真正的修仙。",
				Like:    1,
			},
		}
		res.ChapterTexts = l
		return res, nil
	}

	// 获取真实数据
	contents, err := model.GetLongAIContentList(l.svcCtx.DB, l.ctx, req.BookID)
	if err != nil {
		l.Errorf("Failed to get long AI content list: %v", err)
		return nil, err
	}

	// 转换为types.ChapterTextInfo格式
	var result []types.ChapterTextInfo
	for _, content := range contents {
		fmt.Println("content status", content.Status)
		status := content.Status

		str, err := util.CalcTimeFailedContent(l.svcCtx.DB, l.ctx, content.UpdatedAt, content.Status, content.Id)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("CalcTimeFailed error: %v", err)
			return nil, err
		}
		if str != "" {
			status = str
		}

		// 解析response字段中的数据
		var response struct {
			Chapter map[string]interface{} `json:"chapter"`
			Text    map[string]interface{} `json:"content"`
		}

		if len(content.Response) > 0 {
			err := json.Unmarshal(content.Response, &response)
			if err != nil {
				l.Errorf("Failed to unmarshal response for content ID %d: %v", content.Id, err)
				continue
			}
		}
		chapter := ""
		if contentData, ok := response.Chapter["outline_data"].(map[string]interface{}); ok {
			if content, exists := contentData["content"]; exists {
				if contentStr, isString := content.(string); isString {
					chapter = contentStr
				}
			}
		}

		text := ""
		if contentData, ok := response.Text["content_data"].(map[string]interface{}); ok {
			if content, exists := contentData["content"]; exists {
				if contentStr, isString := content.(string); isString {
					text = contentStr
				}
			}
		}

		chapterInfo := types.ChapterTextInfo{
			ID:      fmt.Sprintf("%d", content.Id),
			Chapter: chapter,
			Text:    text,
			Like:    content.Likes,
			Status:  status,
		}
		result = append(result, chapterInfo)
	}

	res.ChapterTexts = result
	return res, nil
}
