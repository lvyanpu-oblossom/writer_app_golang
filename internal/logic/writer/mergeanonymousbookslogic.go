package writer

import (
	"context"
	"net/http"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MergeAnonymousBooksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMergeAnonymousBooksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MergeAnonymousBooksLogic {
	return &MergeAnonymousBooksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MergeAnonymousBooksLogic) MergeAnonymousBooks(req *types.MergeAnonymousBooksReq) (resp *types.WriterEmptyResp, err error) {
	if req.AnonymousUserId == "" {
		return
	}

	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "用户未登录")
	}

	err = l.svcCtx.BookModel.MergeBooks(l.ctx, req.AnonymousUserId, userID)
	return &types.WriterEmptyResp{}, err
}
