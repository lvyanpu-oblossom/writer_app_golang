package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type LongbookAI struct {
	bun.BaseModel `bun:"table:book"`

	Id         int64          `bun:"book_id"`
	UserId     int64          `bun:"user_id"` // 章节排序字段
	Name       string         `bun:"name"`
	BookType   string         `bun:"column:type"`
	ChapterOut sql.NullString `bun:"chapter_outline"`
	Profile    sql.NullString `bun:"profile"`
	Status     sql.NullString `bun:"status"`
	Extra      sql.NullString `bun:"extra"`
	CreatedAt  time.Time      `bun:"create_at"`
	UpdatedAt  time.Time      `bun:"update_at"`
}

func GetBookByName(db *bun.DB, ctx context.Context, bookName string) (*LongbookAI, error) {
	book := new(LongbookAI)
	err := db.NewSelect().Model(book).Where("name =?", bookName).Limit(1).Scan(ctx)
	if err != nil {
		return nil, err
	}
	return book, err
}

func GetLongBookExtra(db *bun.DB, ctx context.Context, userId string, bookId int64) (*LongbookAI, error) {
	book := new(LongbookAI)
	err := db.NewSelect().Model(book).Where("book_id =?", bookId).
		Where("user_id =?", userId).Limit(1).Scan(ctx)
	if err != nil {
		return nil, err
	}
	return book, err
}

func GetLongBook(db *bun.DB, ctx context.Context, bookId int64) (*LongbookAI, error) {
	book := new(LongbookAI)
	err := db.NewSelect().Model(book).Where("book_id =?", bookId).Limit(1).Scan(ctx)
	if err != nil {
		return nil, err
	}
	return book, err
}

func UpdateExtraAndStatus(db *bun.DB, ctx context.Context, userId string, bookId int64, extra string, status string) error {
	query := db.NewUpdate().Model(&LongbookAI{})

	if userId != "" {
		query = query.Where("user_id =?", userId)
	}

	_, err := query.Where("book_id = ?", bookId).
		Set("extra = ?", extra).
		Set("status = ?", status).
		Set("chapter_outline = ?", "[]").
		Set("update_at = ?", time.Now()).
		Exec(ctx)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}

type LongBookFields struct {
	BookId         int64
	UserId         string
	Extra          string
	Status         string
	ChapterOutline string
}

func UpdateLongBookFields(db *bun.DB, ctx context.Context, opt *LongBookFields) error {
	sql := db.NewUpdate().Model(&LongbookAI{})
	if opt.BookId > 0 {
		sql = sql.Where("book_id = ?", opt.BookId)
	}
	if opt.UserId != "" {
		sql = sql.Where("user_id = ?", opt.UserId)
	}

	if opt.Extra != "" {
		sql = sql.Set("extra = ?", opt.Extra)
	}
	if opt.Status != "" {
		sql = sql.Set("status = ?", opt.Status)
	}
	if opt.ChapterOutline != "" {
		sql = sql.Set("chapter_outline = ?", opt.ChapterOutline)
	}
	sql = sql.Set("update_at = ?", time.Now())
	_, err := sql.Exec(ctx)
	if err != nil {
		fmt.Println("UpdateFields error: ", err)
		return err
	}
	return nil
}

func UpdateBookStatus(db *bun.DB, ctx context.Context, userId string, bookId int64, status string) error {
	query := db.NewUpdate().Model(&LongbookAI{})

	if userId != "" {
		query = query.Where("user_id =?", userId)
	}

	_, err := query.Where("book_id =?", bookId).Set("status = ?", status).
		Set("update_at = ?", time.Now()).Exec(ctx)

	if err != nil {
		fmt.Println("UpdateBookStatus error: ", err)
		return err
	}

	return nil
}
