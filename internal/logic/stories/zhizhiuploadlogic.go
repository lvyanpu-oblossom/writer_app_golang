package stories

import (
	"context"
	"net/http"

	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ZhizhiUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewZhizhiUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ZhizhiUploadLogic {
	return &ZhizhiUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ZhizhiUploadLogic) ZhizhiUpload(r *http.Request, w http.ResponseWriter, req *types.ZhizhiUploadReq) (resp *types.ZhizhiUploadResp, err error) {

	// 获取文件
	_, fileHeader, err := r.FormFile("file")
	if err != nil {
		return nil, err
	}

	zhizhiResp, err := l.svcCtx.ZhiZhiClient.UploadFile(fileHeader, req.FileKey, req.FileType, l.ctx)
	if err != nil {
		return nil, err
	}

	// 返回结果
	return &types.ZhizhiUploadResp{
		Url: zhizhiResp.Data.Url,
	}, nil
}
