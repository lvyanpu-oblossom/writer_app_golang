package ai

import (
	"net/http"

	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetMaintextBatchHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetMaintextBatchReq

		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ai.NewGetMaintextBatchLogic(r.Context(), svcCtx, r)
		resp, err := l.GetMaintextBatch(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
