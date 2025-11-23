package agent

import (
	"encoding/json"
	"net/http"
	"writer_service_golang/internal/config"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/agent"
	"writer_service_golang/internal/svc"
)

func AgentOptimizeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		l := agent.NewAgentOptimizeLogic(r.Context(), svcCtx)
		resp, err := l.AgentOptimize(req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
