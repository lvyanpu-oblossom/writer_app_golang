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

type AgentCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAgentCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentCreateLogic {
	return &AgentCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentCreateLogic) AgentCreate(req *types.AgentCreateReq) (resp *types.AgentCreateResp, err error) {
	// 从context中获取用户ID
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "用户未登录")
	}

	// 创建agent
	params := model.AgentCreateParams{
		UserId:      userID,
		Name:        req.Name,
		Type:        req.Type,
		Sex:         req.Sex,
		Extra:       req.Extra,
		DraftStatus: req.DraftStatus,
	}

	agent, err := l.svcCtx.AgentModel.CreateAgent(l.ctx, params)
	if err != nil {
		l.Errorf("failed to create agent: %v", err)
		return nil, config.ErrorInternalServerError
	}

	// 非草稿时才进行发布
	if req.DraftStatus == 0 {
		agentReq := &zhizhiclient.AgentPublishReq{
			Id:       agent.Id,
			AuthorId: agent.UserId,
			Name:     agent.Name,
			Type:     agent.Type,
			Sex:      agent.Sex,
			Extra:    agent.Extra,
		}
		_, err = l.svcCtx.ZhiZhiClient.AgentPublish(agentReq, l.ctx)
		if err != nil {
			l.Errorf("failed to ZhiZhiClient AgentPublish: %v", err)
			return nil, err
		}
	}

	return &types.AgentCreateResp{Id: agent.Id}, nil
}
