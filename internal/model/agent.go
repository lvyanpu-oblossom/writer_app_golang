package model

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"
	"writer_service_golang/util"

	"github.com/uptrace/bun"
)

type AgentModel struct {
	db *bun.DB
}

type Agent struct {
	bun.BaseModel `bun:"table:agent"`
	Id            int                    `bun:"id,pk" db:"id"`
	UserId        string                 `bun:"user_id" db:"user_id"`
	Name          string                 `bun:"name" db:"name"`
	Type          string                 `bun:"type" db:"type"`
	Sex           string                 `bun:"sex" db:"sex"`
	Extra         map[string]interface{} `bun:"extra" db:"extra"`
	DraftStatus   int                    `bun:"draft_status" db:"draft_status"` // 1草稿 0非草稿
	CreatedAt     time.Time              `bun:"create_at" db:"create_at"`
	UpdatedAt     time.Time              `bun:"update_at" db:"update_at"`
	IsDeleted     int                    `bun:"is_deleted" db:"is_deleted"`
}

// NewAgentModel returns AgentModel instance
func NewAgentModel(db *bun.DB) *AgentModel {
	return &AgentModel{
		db: db,
	}
}

// Insert adds a new agent record
func (m *AgentModel) Insert(ctx context.Context, data *Agent) (*Agent, error) {
	now := time.Now()
	data.CreatedAt = now
	data.UpdatedAt = now
	data.IsDeleted = 0

	result, err := m.db.NewInsert().Model(data).Exec(ctx)
	if err != nil {
		return nil, err
	}
	// 获取新书ID
	id, err := result.LastInsertId()
	if err != nil {
		fmt.Errorf("Get last insert id error: %v", err)
		return nil, err
	}
	data.Id = int(id)

	return data, nil
}

// FindOne finds an agent by id
func (m *AgentModel) FindOne(ctx context.Context, id int) (*Agent, error) {
	var agent Agent
	err := m.db.NewSelect().
		Model(&agent).
		Where("id = ? AND is_deleted = 0", id).
		Scan(ctx)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("agent not found")
		}
		return nil, err
	}

	return &agent, nil
}

// Update updates an agent record
func (m *AgentModel) Update(ctx context.Context, data *Agent) error {
	data.UpdatedAt = time.Now()

	_, err := m.db.NewUpdate().
		Model(data).
		Where("id = ? AND is_deleted = 0", data.Id).
		Exec(ctx)

	return err
}

// Delete soft deletes an agent record
func (m *AgentModel) Delete(ctx context.Context, id int) error {
	now := time.Now()
	_, err := m.db.NewUpdate().
		Model((*Agent)(nil)).
		Set("is_deleted = 1").
		Set("update_at = ?", now).
		Where("id = ? AND is_deleted = 0", id).
		Exec(ctx)

	return err
}

type FindPageAgentsOpt struct {
	UserId string
	Name   string
	Sex    string
	Page   int
	Limit  int
}

type FindPageAgentsResp struct {
	Total       int64    // 总条数
	MaleCount   int64    // 男性数量
	FemaleCount int64    // 女性数量
	OtherCount  int64    // 其他数量
	List        []*Agent // agent列表
}

// buildBaseQuery 构建基础查询条件（排除性别筛选）
func (m *AgentModel) buildBaseQuery(opt *FindPageAgentsOpt) *bun.SelectQuery {
	query := m.db.NewSelect().Model((*Agent)(nil)).Where("is_deleted = 0")

	// 用户ID筛选
	if opt.UserId != "" {
		query = query.Where("user_id = ?", opt.UserId)
	}

	return query
}

// FindPageAgents finds agents with pagination, optionally filtered by user_id
func (m *AgentModel) FindPageAgents(ctx context.Context, opt *FindPageAgentsOpt) (*FindPageAgentsResp, error) {
	var agents []*Agent

	// 构建基础查询条件
	finalQuery := m.buildBaseQuery(opt)

	// 名称/ID搜索条件
	if opt.Name != "" {
		if isNumeric(opt.Name) {
			// 如果是数字，同时匹配ID和名称（ID精准匹配 + 名称模糊匹配）
			finalQuery = finalQuery.WhereGroup(" AND ", func(q *bun.SelectQuery) *bun.SelectQuery {
				return q.Where("id = ?", opt.Name).WhereOr("name LIKE ?", "%"+opt.Name+"%")
			})
		} else {
			// 非数字只进行名称模糊匹配
			finalQuery = finalQuery.Where("name LIKE ?", "%"+opt.Name+"%")
		}
	}

	if opt.Sex != "" {
		finalQuery = finalQuery.Where("sex = ?", opt.Sex)
	}

	// 查询总数
	total, err := finalQuery.Count(ctx)
	if err != nil {
		return nil, err
	}

	// 查询列表数据
	offset := (opt.Page - 1) * opt.Limit
	err = finalQuery.
		Order("create_at DESC").
		Limit(opt.Limit).
		Offset(offset).
		Scan(ctx, &agents)

	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	// 查询各性别数量（复用基础查询条件）

	maleCount, err := m.buildBaseQuery(opt).Where("sex = ?", "male").Count(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	femaleCount, err := m.buildBaseQuery(opt).Where("sex = ?", "female").Count(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	otherCount, err := m.buildBaseQuery(opt).Where("sex = ?", "other").Count(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	return &FindPageAgentsResp{
		Total:       int64(total),
		MaleCount:   int64(maleCount),
		FemaleCount: int64(femaleCount),
		OtherCount:  int64(otherCount),
		List:        agents,
	}, nil
}

// isNumeric 检查字符串是否为纯数字
func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

// AgentCreateParams represents parameters for creating an agent
type AgentCreateParams struct {
	UserId      string
	Name        string
	Type        string
	Sex         string
	Extra       map[string]interface{} // JSON data
	DraftStatus int
}

// CreateAgent creates a new agent with the given parameters
func (m *AgentModel) CreateAgent(ctx context.Context, params AgentCreateParams) (*Agent, error) {
	now := time.Now()
	agent := &Agent{
		UserId:      params.UserId,
		Name:        params.Name,
		Type:        params.Type,
		Sex:         params.Sex,
		Extra:       params.Extra,
		DraftStatus: params.DraftStatus,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return m.Insert(ctx, agent)
}

// AgentUpdateParams represents parameters for updating an agent
type AgentUpdateParams struct {
	Id          int
	UserId      string
	Name        string
	Type        string
	Sex         string
	Extra       map[string]interface{} // JSON data
	DraftStatus int
}

// UpdateAgent updates an existing agent with the given parameters
func (m *AgentModel) UpdateAgent(ctx context.Context, params AgentUpdateParams) error {
	query := m.db.NewUpdate().
		Model((*Agent)(nil)).
		Set("update_at = ?", time.Now()).
		Where("id = ? AND is_deleted = 0", params.Id)

	query = query.Set("draft_status = ?", params.DraftStatus)

	// Only update fields that are provided (non-empty)
	if params.Name != "" {
		query = query.Set("name = ?", params.Name)
	}
	if params.Type != "" {
		query = query.Set("type = ?", params.Type)
	}
	if params.Sex != "" {
		query = query.Set("sex = ?", params.Sex)
	}
	if params.Extra != nil {
		query = query.Set("extra = ?", params.Extra)
	}

	_, err := query.Exec(ctx)
	return err
}
