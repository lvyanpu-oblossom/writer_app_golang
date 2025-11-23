package agent

import (
	"net/http"
	"writer_service_golang/internal/config"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/agent"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

func AgentReoptimizeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AgentReoptimizeReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		l := agent.NewAgentReoptimizeLogic(r.Context(), svcCtx)
		resp, err := l.AgentReoptimize(&req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
