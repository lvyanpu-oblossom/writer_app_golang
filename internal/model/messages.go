// internal/model/messages.go
package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

type Message struct {
	bun.BaseModel `bun:"table:messages"`
	Id            int64     `bun:"id,pk,autoincrement"`
	BookId        int64     `bun:"book_id"`
	UserId        string    `bun:"user_id"`
	Role          string    `bun:"role"` // user\assistant
	Content       string    `bun:"content"`
	Model         string    `bun:"model"`      // 真实模型
	ModelType     string    `bun:"model_type"` // 用户可见
	Likes         int       `bun:"likes"`
	CreatedAt     time.Time `bun:"create_at"`
	UpdatedAt     time.Time `bun:"update_at"`
}

// CreateMessage creates a new message record
func CreateMessage(db *bun.DB, ctx context.Context, data *Message) (*Message, error) {
	data.CreatedAt = time.Now()
	data.UpdatedAt = time.Now()

	res, err := db.NewInsert().Model(data).Exec(ctx)
	if err != nil {
		return nil, err
	}

	data.Id, err = res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return data, nil
}

// GetMessagesByUserAndBook gets messages by user_id and book_id ordered by create_at
func GetMessagesByUserAndBook(db *bun.DB, ctx context.Context, userId string, bookId int64, offset, limit int) ([]*Message, error) {
	var messages []*Message
	err := db.NewSelect().Model(&messages).
		Where("user_id = ?", userId).
		Where("book_id = ?", bookId).
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return []*Message{}, nil
		}
		return nil, err
	}
	return messages, nil
}

// GetRecentMessagesByUserAndBook gets recent messages by user_id and book_id
func GetRecentMessagesByUserAndBook(db *bun.DB, ctx context.Context, userId string, bookId int64, limit int) ([]*Message, error) {
	var messages []*Message
	err := db.NewSelect().Model(&messages).
		Where("user_id = ?", userId).
		Where("book_id = ?", bookId).
		Order("id DESC").
		Limit(limit).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return []*Message{}, nil
		}
		return nil, err
	}
	return messages, nil
}

func GetRecentMessagesByUserAndBookNext(db *bun.DB, ctx context.Context, userId string, bookId int64, limit int, lastId int64) ([]*Message, error) {
	var messages []*Message
	query := db.NewSelect().Model(&messages)

	fmt.Println("lastId", lastId)

	if lastId != 0 {
		query = query.Where("id < ?", lastId)
	}

	err := query.Where("user_id = ?", userId).Where("book_id = ?", bookId).Order("id DESC").Limit(limit).Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return []*Message{}, nil
		}
		return nil, err
	}
	return messages, nil
}

// GetRecentMessagesByUserAndBook gets recent messages by user_id and book_id
func GetRecentMessagesByUserAndBookOrderId(db *bun.DB, ctx context.Context, userId string, bookId int64, limit int, lastId int64) ([]*Message, error) {
	var messages []*Message
	err := db.NewSelect().Model(&messages).
		Where("user_id = ?", userId).
		Where("book_id = ?", bookId).
		Where("id < ?", lastId).
		Order("id DESC").
		Limit(limit + 1).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return []*Message{}, nil
		}
		return nil, err
	}
	return messages, nil
}

func GetAssistantMsgsOrderById(db *bun.DB, ctx context.Context, userId string, bookId int64, limit int, lastId int64) ([]*Message, error) {
	var messages []*Message
	err := db.NewSelect().Model(&messages).
		Where("user_id = ?", userId).
		Where("book_id = ?", bookId).
		Where("id > ?", lastId).
		Where("role = ?", "assistant").
		Limit(limit).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return []*Message{}, nil
		}
		return nil, err
	}
	return messages, nil
}

// UpdateMessageLikes updates the likes status for a message (0: none, 1: like, 2: dislike)
func UpdateMessageLikes(db *bun.DB, ctx context.Context, id int64, likes int) error {
	_, err := db.NewUpdate().Model(&Message{}).
		Set("likes = ?", likes).
		Set("update_at = ?", time.Now()).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

// UpdateMessage updates a message record
func UpdateMessage(db *bun.DB, ctx context.Context, data *Message) error {
	data.UpdatedAt = time.Now()
	_, err := db.NewUpdate().Model(data).
		Where("id = ?", data.Id).
		Where("user_id = ?", data.UserId).
		Where("book_id = ?", data.BookId).
		Exec(ctx)
	return err
}

// DeleteMessage deletes a message record
func DeleteMessage(db *bun.DB, ctx context.Context, id int64) error {
	_, err := db.NewDelete().Model(&Message{}).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

// GetMessageById gets a single message by ID
func GetMessageById(db *bun.DB, ctx context.Context, id int64) (*Message, error) {
	message := new(Message)
	err := db.NewSelect().Model(message).
		Where("id = ?", id).
		Limit(1).
		Scan(ctx)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return message, nil
}

// LikeMessage sets the message status to liked (1)
func LikeMessage(db *bun.DB, ctx context.Context, id int64) error {
	_, err := db.NewUpdate().Model(&Message{}).
		Set("likes = ?", 1).
		Set("update_at = ?", time.Now()).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

// DislikeMessage sets the message status to disliked (2)
func DislikeMessage(db *bun.DB, ctx context.Context, id int64) error {
	_, err := db.NewUpdate().Model(&Message{}).
		Set("likes = ?", 2).
		Set("update_at = ?", time.Now()).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

// ResetMessageLikes resets the message status to none (0)
func ResetMessageLikes(db *bun.DB, ctx context.Context, id int64) error {
	_, err := db.NewUpdate().Model(&Message{}).
		Set("likes = ?", 0).
		Set("update_at = ?", time.Now()).
		Where("id = ?", id).
		Exec(ctx)
	return err
}
