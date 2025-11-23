package agent

import (
	"context"
	"net/http"
	"writer_service_golang/internal/config"

	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AgentDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAgentDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentDeleteLogic {
	return &AgentDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentDeleteLogic) AgentDelete(req *types.AgentDeleteReq) (resp *types.AgentDeleteResp, err error) {
	// 从context中获取用户ID
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "用户未登录")
	}

	// 查询Agent详情
	agent, err := l.svcCtx.AgentModel.FindOne(l.ctx, req.Id)
	if err != nil {
		l.Errorf("failed to find agent: %v", err)
		return nil, config.ErrorAgentNotFound
	}

	// 验证agent是否属于当前用户
	if agent.UserId != userID {
		l.Errorf("failed to find agent userID: %v", err)
		return nil, config.ErrorAgentNotFound
	}

	// 删除Agent（软删除）
	err = l.svcCtx.AgentModel.Delete(l.ctx, req.Id)
	if err != nil {
		l.Errorf("failed to delete agent: %v", err)
		return nil, config.ErrorInternalServerError
	}

	return &types.AgentDeleteResp{}, nil
}
