package writer

import (
	"net/http"
	"writer_service_golang/internal/config"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/writer"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

// 更新作品状态
func UpdateBookPublishStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateBookPublishStatusReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		l := writer.NewUpdateBookPublishStatusLogic(r.Context(), svcCtx)
		resp, err := l.UpdateBookPublishStatus(&req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
