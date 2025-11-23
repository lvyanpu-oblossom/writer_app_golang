package model

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type ChapterForInsert struct {
	bun.BaseModel `bun:"table:chapters"`

	Id          int64     `bun:"chapter_id"`
	Position    int64     `bun:"position"` // 章节排序字段
	BookId      int64     `bun:"book_id"`
	Title       string    `bun:"title"`
	Content     string    `bun:"content"`
	WordCount   int64     `bun:"word_count"`
	CreatedAt   time.Time `bun:"create_at"`
	UpdatedAt   time.Time `bun:"update_at"`
	RichContent string    `bun:"rich_content"`
}

func InsertChapter(db *bun.DB, data *ChapterForInsert) error {
	_, err := db.NewInsert().Model(data).Exec(context.Background())
	return err
}

func InsertChapters(db *bun.DB, ctx context.Context, data []ChapterForInsert) error {
	_, err := db.NewInsert().Model(&data).Exec(ctx)
	if err != nil {
		fmt.Println("InsertChapters => ", err)
		return err // 返回错误而不是 panic
	}
	return nil // 添加返回语句
}
