package writer

import (
	"net/http"
	"net/url"
	"strconv"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/logic/writer"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ExportBookContentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GetBookContentReq
		if err := httpx.Parse(r, &req); err != nil {
			resp := map[string]interface{}{
				"type": "parameter_invalid",
				"msg":  err.Error(),
			}
			w.WriteHeader(http.StatusBadRequest)
			httpx.OkJsonCtx(r.Context(), w, resp)
			return
		}

		l := writer.NewExportBookContentLogic(r.Context(), svcCtx)
		content, filename, err := l.ExportBookContent(&req)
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
			return
		}

		// 设置文件下载的 HTTP 头
		w.Header().Set("Content-Type", "application/msword")
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.QueryEscape(filename))
		w.Header().Set("Content-Length", strconv.Itoa(len(content)))

		// 写入文件内容
		w.WriteHeader(http.StatusOK)
		w.Write(content)
	}
}
