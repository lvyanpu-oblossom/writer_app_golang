package model

import (
	"context"

	"github.com/uptrace/bun"
)

type Inspiration struct {
	bun.BaseModel `bun:"table:inspiration"`
	Id            int    `bun:"id,pk,autoincrement"`
	Content       string `bun:"content"`
}

// Random 随机获取一条灵感
func (m *Inspiration) Random(ctx context.Context, db *bun.DB) (*Inspiration, error) {
	var inspiration Inspiration
	err := db.NewSelect().Model(&inspiration).OrderExpr("RAND()").Limit(1).Scan(ctx)
	return &inspiration, err
}
