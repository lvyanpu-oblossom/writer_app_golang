// internal/model/ailike.go
package model

import (
	"context"
	"fmt"
	"time"
	"writer_service_golang/util"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type AiLikeModel struct {
	conn  sqlx.SqlConn
	table string
}

type AiLike struct {
	Id int64 `db:"id"`
	//AiContentId int64     `db:"ai_content_id"`
	ModelName string    `db:"model_name"`
	UserId    string    `db:"user_id"`
	Like      int       `db:"likes"` // 0-none, 1-like, 2-dislike
	CreatedAt time.Time `db:"create_at"`
	UpdatedAt time.Time `db:"update_at"`
}

// NewAiLikeModel returns AiLikeModel instance
func NewAiLikeModel(conn sqlx.SqlConn) *AiLikeModel {
	return &AiLikeModel{
		conn:  conn,
		table: "`ai_content`",
	}
}

// InsertOrUpdate adds or updates an AI like record
func (m *AiLikeModel) InsertOrUpdate(ctx context.Context, data *AiLike) error {
	// Check if record exists
	query := fmt.Sprintf("SELECT id FROM %s WHERE id = ? AND user_id = ? LIMIT 1", m.table)
	var id int64
	err := m.conn.QueryRowCtx(ctx, &id, query, data.Id, data.UserId)

	now := time.Now()
	data.UpdatedAt = now

	if err == nil {
		// Update existing record
		data.Id = id
		updateQuery := fmt.Sprintf("UPDATE %s SET likes = ?, model_name = ?, update_at = ? WHERE id = ?", m.table)
		_, err := m.conn.ExecCtx(ctx, updateQuery, data.Like, data.ModelName, data.UpdatedAt, data.Id)
		return err
	} else if util.ParseDBQueryError(err) != nil {
		// Insert new record
		data.CreatedAt = now
		insertQuery := fmt.Sprintf("INSERT INTO %s (model_name, user_id, likes, create_at, update_at) VALUES (?, ?, ?, ?, ?)", m.table)
		_, err := m.conn.ExecCtx(ctx, insertQuery, data.ModelName, data.UserId, data.Like, data.CreatedAt, data.UpdatedAt)
		return err
	}

	return err
}

// FindByContentId gets like records for a specific AI content
func (m *AiLikeModel) FindByContentId(ctx context.Context, aiContentId int64) ([]*AiLike, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE ai_content_id = ? ORDER BY create_at DESC", m.table)
	var likes []*AiLike
	err := m.conn.QueryRowsCtx(ctx, &likes, query, aiContentId)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	return likes, nil
}
