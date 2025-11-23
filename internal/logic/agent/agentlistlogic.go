package agent

import (
	"context"
	"net/http"
	"writer_service_golang/internal/config"
	"writer_service_golang/internal/model"

	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AgentListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAgentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AgentListLogic {
	return &AgentListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AgentListLogic) AgentList(req *types.AgentListReq) (resp *types.AgentListResp, err error) {
	// 从context中获取用户ID
	userID := middleware.GetUserID(l.ctx)
	if userID == "" {
		return nil, config.NewCodeError(http.StatusUnauthorized, "用户未登录")
	}

	// 构建查询选项
	opt := &model.FindPageAgentsOpt{
		UserId: userID,
		Name:   req.Name,
		Sex:    req.Sex,
		Page:   req.Page,
		Limit:  req.Limit,
	}

	// 查询Agent列表（只查询属于当前用户的agents）
	result, err := l.svcCtx.AgentModel.FindPageAgents(l.ctx, opt)
	if err != nil {
		l.Errorf("failed to find agents: %v", err)
		return nil, config.ErrorAgentNotFound
	}

	// 构造响应数据
	var agentItems []types.AgentItem
	for _, agent := range result.List {
		agentItem := types.AgentItem{
			Id:          agent.Id,
			Name:        agent.Name,
			Type:        agent.Type,
			Sex:         agent.Sex,
			Extra:       agent.Extra,
			DraftStatus: agent.DraftStatus,
			UpdateAt:    config.FormatTime(agent.UpdatedAt),
		}
		agentItems = append(agentItems, agentItem)
	}

	return &types.AgentListResp{
		Total:       result.Total,
		MaleCount:   result.MaleCount,
		FemaleCount: result.FemaleCount,
		OtherCount:  result.OtherCount,
		Data:        agentItems,
	}, nil
}
