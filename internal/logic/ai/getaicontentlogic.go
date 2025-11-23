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

type GetAIContentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetAIContentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAIContentLogic {
	return &GetAIContentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetAIContentLogic) GetAIContent(req *types.GetAIContentReq) (resp *types.GetAIContentRsp, err error) {
	// todo: add your logic here and delete this line

	if req.BookID != 0 && req.ContentId != 0 {
		content, err := model.GetLongAIContentById(l.svcCtx.DB, l.ctx, req.BookID, req.ContentId)
		if err != nil {
			fmt.Println("GetLongAIContentById error: ", err)
			return nil, err
		}

		status := content.Status

		// 处理AI超时失败
		str, err := util.CalcTimeFailedContent(l.svcCtx.DB, l.ctx, content.UpdatedAt, content.Status, content.Id)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("CalcTimeFailed error: %v", err)
			return nil, err
		}
		if str != "" {
			status = str
		}

		var response struct {
			Chapter map[string]interface{} `json:"chapter"`
			Text    map[string]interface{} `json:"content"`
		}

		if content.Response != nil && len(content.Response) > 0 {
			err := json.Unmarshal(content.Response, &response)
			if err != nil {
				l.Errorf("Failed to unmarshal response for content ID %d: %v", content.Id, err)
				return nil, err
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

		return &types.GetAIContentRsp{
			ID:      fmt.Sprintf("%d", content.Id),
			Chapter: chapter,
			Text:    text,
			Like:    content.Likes,
			Status:  status,
		}, nil
	}

	return
}
