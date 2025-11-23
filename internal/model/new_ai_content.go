package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"
	"writer_service_golang/util"

	"github.com/uptrace/bun"
)

type AiContentNewModel struct {
	bun.BaseModel `bun:"table:ai_content"`

	Id               int64          `db:"book_id"`
	Name             string         `db:"name"`
	UserId           string         `db:"user_id"`
	BookType         string         `db:"type" default:"short"`
	Outline          sql.NullString `db:"outline"`
	ChapterOut       sql.NullString `db:"chapter_outline"`
	Profile          sql.NullString `db:"profile"`
	Status           sql.NullString `db:"status"`
	Extra            sql.NullString `db:"extra"`
	WordCount        int64          `db:"word_count"` // 正文字数
	Discount         int64          `db:"discount"`   // 优惠剩余字数
	CreatedAt        time.Time      `db:"create_at"`
	UpdatedAt        time.Time      `db:"update_at"`
	ParentInputId    int64          `db:"parent_input_id"`
	Request          sql.NullString `db:"request"`
	ModelName        string         `db:"model_name"`
	InferenceParams  sql.NullString `db:"inference_params"`
	Latency          float64        `db:"latency"`
	Applied          bool           `db:"applied"`
	Edited           bool           `db:"edited"`
	Regenerated      bool           `db:"regenerated"`
	PreGenerateId    int64          `db:"pre_generate_id"`
	CompletionTokens int64          `db:"completion_tokens"`
	PromptTokens     int64          `db:"prompt_tokens"`
	ReasoningTokens  int64          `db:"reasoning_tokens"`
	Cost             float64        `db:"cost"`
}

func UpdateAIContent(ctx context.Context, db *bun.DB, id int64, extra map[string]interface{}) error {
	ai_content := &AiContentNewModel{
		Id: id,
	}

	query := db.NewUpdate().Model(ai_content)

	allowedFields := []string{"request", "model_name", "inference_params", "latency", "reasoning_tokens", "prompt_tokens", "completion_tokens", "cost", "edited", "pre_generate_id", "applied", "parent_input_id", "regenerated"} // 示例允许的字段
	for key, value := range extra {
		if util.StringSliceContains(allowedFields, key) {
			query.Set(fmt.Sprintf("%s = ?", key), value)
		}
	}

	_, err := query.Where("id = ?", id).Exec(ctx)
	return err
}
