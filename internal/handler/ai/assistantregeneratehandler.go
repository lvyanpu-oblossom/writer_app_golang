package ai

import (
	"net/http"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// AI助手重新生成
func AssistantRegenerateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssistantRegenerateReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		l := ai.NewAssistantRegenerateLogic(r.Context(), svcCtx, w, r)
		_, err := l.AssistantRegenerate(&req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		}

		return
	}
}
