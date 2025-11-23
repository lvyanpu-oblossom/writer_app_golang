package writer

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/writer"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

// 调整某作品的章节顺序
func UpdateChaptersOrderHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateChaptersOrderReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := writer.NewUpdateChaptersOrderLogic(r.Context(), svcCtx)
		resp, err := l.UpdateChaptersOrder(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
