package ai

import (
	"net/http"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
)

// AI生成灵感
func InspirationHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.InspirationReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}
		l := ai.NewInspirationLogic(r.Context(), svcCtx)
		resp, err := l.Inspiration(&req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
