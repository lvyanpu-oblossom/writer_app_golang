package model

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type LongAIContent struct {
	bun.BaseModel `bun:"table:ai_content"`
	Id            int64           `bun:"id,pk,autoincrement"`
	BookId        int64           `bun:"book_id"`
	Likes         int             `bun:"likes"`
	ParentInputId int             `bun:"parent_input_id"`
	Type          string          `bun:"column:type"`
	Status        string          `bun:"status"`
	Response      json.RawMessage `bun:"response"`
	Request       json.RawMessage `bun:"request"`
	Extra         sql.NullString  `bun:"extra"`
	CreatedAt     time.Time       `bun:"create_at"`
	UpdatedAt     time.Time       `bun:"update_at"`
}

const LongAIContentType = "long_chapter_text"

type LongAIContentFields struct {
	Id            int64
	BookId        int64
	Likes         int
	ParentInputId int
	Type          string
	Response      json.RawMessage
	Request       json.RawMessage
	Extra         string
	Status        string
}

func CreateLongAIContent(db *bun.DB, ctx context.Context, fields *LongAIContentFields) (*LongAIContent, error) {
	content := &LongAIContent{
		BookId:        fields.BookId,
		ParentInputId: fields.ParentInputId,
		Type:          LongAIContentType,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if fields.Response != nil {
		content.Response = fields.Response
	}

	if fields.Request != nil {
		content.Request = fields.Request
	}

	if fields.Extra != "" {
		content.Extra = sql.NullString{String: fields.Extra, Valid: true}
	}

	if fields.Status != "" {
		content.Status = fields.Status
	}

	res, err := db.NewInsert().Model(content).Exec(ctx)
	if err != nil {
		fmt.Println("CreateLongAIContent error: ", err)
		return nil, err
	}

	content.Id, err = res.LastInsertId()
	if err != nil {
		fmt.Println("res.LastInsertId error: ", err)
		return nil, err
	}
	return content, nil
}

func UpdateLongAIContentFields(db *bun.DB, ctx context.Context, opt *LongAIContentFields) error {
	sql := db.NewUpdate().Model(&LongAIContent{})

	if opt.Id > 0 {
		sql = sql.Where("id = ?", opt.Id)
	}
	if opt.BookId > 0 {
		sql = sql.Where("book_id = ?", opt.BookId)
	}
	if opt.ParentInputId > 0 {
		sql = sql.Where("parent_input_id = ?", opt.ParentInputId)
	}
	if opt.Type != "" {
		sql = sql.Where("type = ?", opt.Type)
	}

	if opt.Likes >= 0 {
		sql = sql.Set("likes = ?", opt.Likes)
	}
	if opt.Response != nil {
		sql = sql.Set("response = ?", opt.Response)
	}
	if opt.Request != nil {
		sql = sql.Set("request = ?", opt.Request)
	}
	if opt.Extra != "" {
		sql = sql.Set("extra = ?", opt.Extra)
	}
	if opt.Status != "" {
		sql = sql.Set("status =?", opt.Status)
	}

	sql = sql.Set("update_at = ?", time.Now())

	_, err := sql.Exec(ctx)
	if err != nil {
		fmt.Println("UpdateLongAIContentFields error: ", err)
		return err
	}
	return nil
}

func GetLongAIContentByNumber(db *bun.DB, ctx context.Context, bookId int64, number int) (*LongAIContent, error) {
	book := new(LongAIContent)
	err := db.NewSelect().Model(book).
		Where("book_id =?", bookId).
		Where("parent_input_id =?", number).
		Where("type =?", LongAIContentType).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return book, nil
}

func GetLongAIContentById(db *bun.DB, ctx context.Context, bookId int64, number int64) (*LongAIContent, error) {
	book := new(LongAIContent)
	query := db.NewSelect().Model(book)
	if bookId != 0 {
		query = query.Where("book_id =?", bookId)
	}
	err := query.
		Where("id =?", number).
		Where("type =?", LongAIContentType).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return book, nil
}

// GetLongAIContentList 获取长篇AI内容列表
func GetLongAIContentList(db *bun.DB, ctx context.Context, bookId int64) ([]LongAIContent, error) {
	var contents []LongAIContent
	err := db.NewSelect().Model(&contents).
		Where("book_id = ?", bookId).
		Where("type = ?", LongAIContentType).
		Order("parent_input_id ASC").
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return []LongAIContent{}, nil
		}
		return nil, err
	}

	return contents, nil
}

func UpdateStatus(db *bun.DB, ctx context.Context, contentId int64, status string) error {
	_, err := db.NewUpdate().Model(&LongAIContent{}).
		Set("status = ?", status).
		Set("update_at = ?", time.Now()).
		Where("id = ?", contentId).
		Exec(ctx)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}
