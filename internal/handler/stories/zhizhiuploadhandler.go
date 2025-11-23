package stories

import (
	"net/http"
	"writer_service_golang/internal/config"

	"github.com/zeromicro/go-zero/rest/httpx"
	"writer_service_golang/internal/logic/stories"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"
)

func ZhizhiUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ZhizhiUploadReq
		if err := httpx.Parse(r, &req); err != nil {
			config.HandleParseResponse(w, r, err)
			return
		}

		// 创建逻辑处理器并设置HTTP上下文
		l := stories.NewZhizhiUploadLogic(r.Context(), svcCtx)

		// 处理上传请求
		resp, err := l.ZhizhiUpload(r, w, &req)
		if err != nil {
			config.HandleErrorResponse(w, r, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
