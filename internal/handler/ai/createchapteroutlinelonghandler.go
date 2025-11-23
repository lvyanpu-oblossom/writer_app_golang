package ai

import (
	"net/http"
	"writer_service_golang/internal/config"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

// 生成章纲Long
func CreateChapterOutlineLongHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateChapterOutlineLongReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		l := ai.NewCreateChapterOutlineLongLogic(r.Context(), svcCtx)
		resp, err := l.CreateChapterOutlineLong(&req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
