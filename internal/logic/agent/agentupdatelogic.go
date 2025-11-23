package agent

import (
	"context"
	"net/http"
	"writer_service_golang/internal/config"
	zhizhiclient "writer_service_golang/internal/lib/zhizhi_client"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/model"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AgentUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAgentUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentUpdateLogic {
	return &AgentUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentUpdateLogic) AgentUpdate(req *types.AgentUpdateReq) (resp *types.AgentUpdateResp, err error) {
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

	// 更新Agent
	err = l.svcCtx.AgentModel.UpdateAgent(l.ctx, model.AgentUpdateParams{
		Id:          req.Id,
		Name:        req.Name,
		Type:        req.Type,
		Sex:         req.Sex,
		Extra:       req.Extra,
		DraftStatus: req.DraftStatus,
	})
	if err != nil {
		l.Errorf("failed to update agent: %v", err)
		return nil, config.ErrorInternalServerError
	}
	// 非草稿时才进行发布
	if req.DraftStatus == 0 {
		agentReq := &zhizhiclient.AgentPublishReq{
			Id:       req.Id,
			AuthorId: agent.UserId,
			Name:     req.Name,
			Type:     req.Type,
			Sex:      req.Sex,
			Extra:    req.Extra,
		}
		_, err = l.svcCtx.ZhiZhiClient.AgentPublish(agentReq, l.ctx)
		if err != nil {
			l.Errorf("failed to ZhiZhiClient AgentPublish: %v", err)
			return nil, err
		}
	}

	return &types.AgentUpdateResp{}, nil
}
