// internal/model/aicontent.go
package model

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type AiContentModel struct {
	conn  sqlx.SqlConn
	table string
}

type AiContent struct {
	Id               int64           `db:"id"`
	BookId           int64           `db:"book_id"`
	Type             string          `db:"type"` // continuation or polish
	Response         json.RawMessage `db:"response"`
	CreatedAt        time.Time       `db:"create_at"`
	UpdatedAt        time.Time       `db:"update_at"`
	Extra            sql.NullString  `db:"extra"`
	ParentInputId    int64           `db:"parent_input_id"`
	Request          sql.NullString  `db:"request"`
	ModelName        string          `db:"model_name"`
	InferenceParams  sql.NullString  `db:"inference_params"`
	Latency          float64         `db:"latency"`
	Applied          bool            `db:"applied"`
	Edited           bool            `db:"edited"`
	Regenerated      bool            `db:"regenerated"`
	PreGenerateId    int64           `db:"pre_generate_id"`
	CompletionTokens int64           `db:"completion_tokens"`
	PromptTokens     int64           `db:"prompt_tokens"`
	ReasoningTokens  int64           `db:"reasoning_tokens"`
	Cost             float64         `db:"cost"`
}

// History item for response
type HistoryContentItem struct {
	Id        int64          `db:"id"`
	BookId    int64          `db:"book_id"`
	Type      string         `db:"type"`
	ModelName string         `db:"model_name"`
	Content   string         `db:"content"`
	Like      int            `db:"likes"`
	CreatedAt time.Time      `db:"create_at"`
	UpdatedAt time.Time      `db:"update_at"`
	Extra     sql.NullString `db:"extra"`
}

// NewAiContentModel returns AiContentModel instance
func NewAiContentModel(conn sqlx.SqlConn) *AiContentModel {
	return &AiContentModel{
		conn:  conn,
		table: "`ai_content`",
	}
}

// Insert adds a new AI content record
func (m *AiContentModel) Insert(ctx context.Context, data *AiContent) (sql.Result, error) {
	now := time.Now()
	data.CreatedAt = now
	data.UpdatedAt = now

	var fields []string
	var placeholders []string
	var args []interface{}

	// 定义一个辅助函数来添加字段
	addField := func(fieldName string, value interface{}) {
		fields = append(fields, fieldName)
		placeholders = append(placeholders, "?")
		args = append(args, value)
	}

	// 手动检查每个字段
	if data.BookId != 0 {
		addField("book_id", data.BookId)
	}
	if data.Type != "" {
		addField("type", data.Type)
	}
	if len(data.Response) > 0 {
		addField("response", data.Response)
	}
	addField("create_at", data.CreatedAt)
	addField("update_at", data.UpdatedAt)
	if data.Extra.Valid {
		addField("extra", data.Extra.String)
	}
	if data.ParentInputId != 0 {
		addField("parent_input_id", data.ParentInputId)
	}
	if data.Request.Valid {
		addField("request", data.Request.String)
	}
	if data.ModelName != "" {
		addField("model_name", data.ModelName)
	}
	if data.InferenceParams.Valid {
		addField("inference_params", data.InferenceParams.String)
	}
	if data.Latency != 0 {
		addField("latency", data.Latency)
	}
	if data.Applied {
		addField("applied", data.Applied)
	}
	if data.Edited {
		addField("edited", data.Edited)
	}
	if data.Regenerated {
		addField("regenerated", data.Regenerated)
	}
	if data.PreGenerateId != 0 {
		addField("pre_generate_id", data.PreGenerateId)
	}
	if data.Cost != 0 {
		addField("cost", data.Cost)
	}
	if data.CompletionTokens != 0 {
		addField("completion_tokens", data.CompletionTokens)
	}
	if data.PromptTokens != 0 {
		addField("prompt_tokens", data.PromptTokens)
	}
	if data.ReasoningTokens != 0 {
		addField("reasoning_tokens", data.ReasoningTokens)
	}

	// 构建 SQL 语句
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", m.table, strings.Join(fields, ", "), strings.Join(placeholders, ", "))
	return m.conn.ExecCtx(ctx, query, args...)
}

// FindOne gets a single AI content record by ID
func (m *AiContentModel) FindOne(ctx context.Context, id int64) (*AiContent, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE id = ? LIMIT 1", m.table)
	var resp AiContent
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	return &resp, nil
}

// FindHistory gets AI content history with pagination
func (m *AiContentModel) FindHistory(ctx context.Context, bookId int64, historyType string, next, pageSize int) ([]*HistoryContentItem, int, error) {
	query := `
		SELECT ac.id, ac.book_id, ac.type, ac.extra,
		       JSON_UNQUOTE(JSON_EXTRACT(ac.response, '$.model_name')) AS model_name,
		       JSON_UNQUOTE(JSON_EXTRACT(ac.response, '$.content')) AS content, ac.likes, ac.create_at, ac.update_at
		FROM ai_content ac
		WHERE ac.book_id = ? AND ac.type = ? AND ac.id > ?
		ORDER BY ac.create_at DESC
		LIMIT ?
	`

	var items []*HistoryContentItem
	err := m.conn.QueryRowsCtx(ctx, &items, query, bookId, historyType, next, pageSize+1)
	if err != nil {
		return nil, 0, util.ParseDBQueryError(err)
	}

	var nextValue int
	if len(items) > pageSize {
		nextValue = int(items[pageSize].Id)
		items = items[:pageSize]
	}

	return items, nextValue, nil
}

func (m *AiContentModel) UpdateContentLikes(ctx context.Context, likes int, id int64) error {
	now := time.Now()

	query := fmt.Sprintf("UPDATE %s SET likes = ?, update_at = ? WHERE id = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, likes, now, id)
	if err != nil {
		return err
	}
	return nil
}
