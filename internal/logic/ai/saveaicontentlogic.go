package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveAIContentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveAIContentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveAIContentLogic {
	return &SaveAIContentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveAIContentLogic) SaveAIContent(req *types.SaveAIContentReq) (resp *types.SaveAIContentRsp, err error) {
	// todo: add your logic here and delete this line
	if req.Extra != nil {
		content, err := model.GetLongAIContentById(l.svcCtx.DB, l.ctx, req.BookID, req.ContentId)
		if err != nil {
			fmt.Println("GetLongAIContentById error: ", err)
			return nil, err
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

			chapter := req.Extra["chapter"].(string)
			if chapter != "" {
				m := response.Chapter["outline_data"].(map[string]interface{})
				m["content"] = chapter
			}

			text := req.Extra["text"].(string)
			if text != "" {
				m := response.Text["content_data"].(map[string]interface{})
				m["content"] = text
			}

			responseBytes, err := json.Marshal(response)
			if err != nil {
				fmt.Println("Marshal response error: ", err)
				return nil, err
			}

			updateData := &model.LongAIContentFields{
				Id:       req.ContentId,
				BookId:   req.BookID,
				Response: json.RawMessage(responseBytes),
			}

			err = model.UpdateLongAIContentFields(l.svcCtx.DB, l.ctx, updateData)
			if err != nil {
				fmt.Println("UpdateLongAIContentFields error: ", err)
				return nil, err
			}
		}
	} else {
		return nil, errors.New("extra is nil")
	}
	return nil, nil
}
