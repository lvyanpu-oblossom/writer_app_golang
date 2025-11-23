package ai

import (
	"net/http"

	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 生成章纲
func CreateChapterOutlineHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateChapterOutlineReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := ai.NewCreateChapterOutlineLogic(r.Context(), svcCtx, w, r)
		resp, err := l.CreateChapterOutline(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			// Response is already written in streaming mode
			// Only use OkJson if not in streaming mode
			if (resp != nil && resp.Chapters != nil) || req.BookType == "long" || !req.Stream {
				httpx.OkJsonCtx(r.Context(), w, resp)
			}
		}
	}
}
