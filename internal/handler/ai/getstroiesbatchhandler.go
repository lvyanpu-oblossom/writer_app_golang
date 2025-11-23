package ai

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

func GetStroiesBatchHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetStroiesBatchReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ai.NewGetStroiesBatchLogic(r.Context(), svcCtx)
		resp, err := l.GetStroiesBatch(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
