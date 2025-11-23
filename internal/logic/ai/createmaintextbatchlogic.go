package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateMaintextBatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateMaintextBatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMaintextBatchLogic {
	return &CreateMaintextBatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateMaintextBatchLogic) CreateMaintextBatch(req *types.CreateMaintextBatchReq) (resp *types.CreateMaintextBatchResp, err error) {
	if req.BookType == "autobiography" {
		if len(req.Stories) == 0 {
			return &types.CreateMaintextBatchResp{
				Success: false,
			}, nil
		}

		ctx, cancel1 := context.WithTimeout(context.Background(), 1*time.Minute)
		defer cancel1()

		tempMap := map[string]interface{}{
			"style":   req.ExtBody["style"],
			"stories": req.Stories,
		}

		tempExtraStr, err := json.Marshal(tempMap)

		if err != nil {
			l.Error("Failed to marshal extra", logx.Field("error", err.Error()))
			return nil, err
		}

		// 计算字数,检查余额
		wordCount := len(req.Stories) * 500
		token := middleware.GetToken(l.ctx)
		fmt.Println("WordCount => ", wordCount)
		err = CheckBalance(l.ctx, token, int64(wordCount))

		if err != nil {
			fmt.Println("CheckBalance => ", err)
			return &types.CreateMaintextBatchResp{
				Success: false,
			}, err
		}

		err = l.svcCtx.ChapterModel.DeleteByBookId(l.ctx, req.BookID)
		if err != nil {
			l.Error("Failed to delete chapter", logx.Field("error", err.Error()))
			return nil, err
		}

		reqBody := map[string]interface{}{
			"generate_type": req.BookType,
			"style":         req.ExtBody["style"],
			"callback_url":  l.svcCtx.Config.WriterService.URL + "/writer/book/" + strconv.FormatInt(req.BookID, 10) + "/ai/get_maintext",
			"Authorization": token,
		}

		stroies := []map[string]interface{}{}

		for _, story := range req.Stories {
			story, ok := story["story"].(map[string]interface{})
			if !ok {
				l.Error("Failed to get story", logx.Field("error", "story is not a map"))
				continue
			}

			developmentActions := []string{}

			if story["actions"] != nil && len(story["actions"].([]interface{})) > 0 {
				for idx, action := range story["actions"].([]interface{}) {
					actionStr := action.(map[string]interface{})["subjective_time"].(string) + "," + action.(map[string]interface{})["objective_time"].(string) + "," + action.(map[string]interface{})["event_description"].(string)
					if idx == 0 {
						story["origin"] = map[string]interface{}{"context": actionStr}
					} else if idx == len(story["actions"].([]interface{}))-1 {
						story["resolution"] = actionStr
					} else {
						developmentActions = append(developmentActions, actionStr)
					}
				}

				story["development"] = map[string]interface{}{
					"actions": developmentActions,
				}
			}

			stroies = append(stroies, story)
		}

		reqBody["stories"] = stroies

		reqJSON, err := json.Marshal(reqBody)
		if err != nil {
			l.Error("Failed to marshal request body", logx.Field("error", err.Error()))
			return nil, err
		}

		aiServiceURL := l.svcCtx.Config.ModelConf.ModelUrl + "/api/gen_content"

		// Create HTTP request
		httpReq, err := l.createHTTPRequest(aiServiceURL, reqJSON)
		if err != nil {
			l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
			return nil, err
		}

		// Send the request
		client := &http.Client{}
		httpResp, err := client.Do(httpReq)
		if err != nil {
			l.Error("Failed to send request to AI service", logx.Field("error", err.Error()))
			return nil, err
		}

		defer httpResp.Body.Close()
		fmt.Println(httpResp.StatusCode)

		if httpResp.StatusCode != http.StatusOK {
			return nil, errors.New("failed to get response from AI service")
		}

		err = l.svcCtx.BookModel.UpdateExtra(ctx, req.BookID, string(tempExtraStr), "text_generating")
		if err != nil {
			l.Error("Failed to update extra", logx.Field("error", err.Error()))
			return nil, err
		}
	}

	resp = &types.CreateMaintextBatchResp{Success: true}
	return
}

func (l *CreateMaintextBatchLogic) callSyncApi(req *types.CreateMaintextBatchReq) (resp *types.CreateMaintextBatchResp, err error) {
	syncApiUrl := l.svcCtx.Config.WriterService.URL + "/writer/book/" + strconv.FormatInt(req.BookID, 10) + "/ai/main_text_batch_sync"
	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	token := middleware.GetToken(l.ctx)
	_, code, err := util.HttpPostJsonWithToken(syncApiUrl, token, reqData)
	if err != nil {
		return nil, err
	}
	if code != 200 {
		return nil, errors.New("call sync api failed, code: " + strconv.Itoa(code))
	}
	return &types.CreateMaintextBatchResp{Success: true}, nil
}

func (l *CreateMaintextBatchLogic) createHTTPRequest(url string, reqJSON []byte) (*http.Request, error) {
	fmt.Println(http.MethodPost, url, strings.NewReader(string(reqJSON)))
	httpReq, err := http.NewRequestWithContext(l.ctx, http.MethodPost, url, strings.NewReader(string(reqJSON)))
	if err != nil {
		l.Error("Failed to create HTTP request", logx.Field("error", err.Error()))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	return httpReq, nil
}
