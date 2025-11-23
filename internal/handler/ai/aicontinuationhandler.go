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

func AiContinuationHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ContinuationReq
		if err := httpx.Parse(r, &req); err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		// If streaming is requested, handle it differently
		if req.Stream {
			// Create logic with request and response objects
			l := ai.NewAiContinuationLogic(r.Context(), svcCtx, w, r)
			_, err := l.AiContinuation(&req)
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

		// For non-streaming requests, use regular handling
		l := ai.NewAiContinuationLogic(r.Context(), svcCtx, w, r)
		resp, err := l.AiContinuation(&req)
		if err != nil {
			if codeErr, ok := err.(*config.CodeError); ok {
				errResp := map[string]interface{}{
					"type": codeErr.Error(),
				}
				w.WriteHeader(codeErr.Code)
				httpx.OkJsonCtx(r.Context(), w, errResp)
			} else {
				errResp := map[string]interface{}{
					"type": "internal_error",
					"msg":  err.Error(),
				}
				w.WriteHeader(http.StatusInternalServerError)
				httpx.OkJsonCtx(r.Context(), w, errResp)
			}
		} else {
			if resp != nil {
				resp := map[string]interface{}{
					"data": resp,
				}
				httpx.OkJsonCtx(r.Context(), w, resp)
			} else {
				httpx.Ok(w)
			}
		}
	}
}
