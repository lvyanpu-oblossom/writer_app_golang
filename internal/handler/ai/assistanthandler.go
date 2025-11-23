package ai

import (
	"net/http"
	"writer_service_golang/internal/config"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

// AI助手
func AssistantHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssistantReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		l := ai.NewAssistantLogic(r.Context(), svcCtx, w, r)
		_, err := l.Assistant(&req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		}

		return
	}
}
