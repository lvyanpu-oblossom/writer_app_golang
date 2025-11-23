package ai

import (
	"net/http"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/logic/ai"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// AI扩写
func AiExpandHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ExpandReq
		if err := httpx.Parse(r, &req); err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		if req.Stream {
			// Create logic with request and response objects
			l := ai.NewAiExpandLogic(r.Context(), svcCtx, w, r)
			_, err := l.AiExpand(&req)
			if err != nil {
				// If error occurs after streaming has started, we can't do much
				// since headers may already be sent
				l.Error("Streaming error", logx.Field("error", err.Error()))
				if codeErr, ok := err.(*config.CodeError); ok {
					errResp := map[string]interface{}{
						"type": "internal_error",
						"msg":  codeErr.Error(),
					}
					w.WriteHeader(codeErr.Code)
					httpx.OkJsonCtx(r.Context(), w, errResp)
				}
			}
			// No need to write response, it's already being streamed
			return
		}
		return
	}
}
