package util

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

func Init() []map[string]interface{} {
	statusList := []map[string]interface{}{
		{"status": "worldview_generating", "failed": "worldview_failed", "timeout": time.Duration(5)},
		{"status": "stage_generating", "failed": "stage_failed", "timeout": time.Duration(5)},
		{"status": "outline_generating", "failed": "outline_failed", "timeout": time.Duration(10)},
		{"status": "chapter_generating", "failed": "chapter_failed", "timeout": time.Duration(10)},
		{"status": "text_generating", "failed": "text_failed", "timeout": time.Duration(5)},
	}
	return statusList
}

// contains 判断字符串切片是否包含指定元素
func hasFailed(slice []map[string]interface{}, status string, t time.Time) string {
	failedStatus := ""
	for _, s := range slice {
		if s["status"] == status {
			tenMinutesLater := t.Add(s["timeout"].(time.Duration) * time.Minute)
			now := time.Now()

			isFailed := now.After(tenMinutesLater)
			if isFailed {
				failedStatus = s["failed"].(string)
				break
			} else {
				failedStatus = ""
			}
		}
	}
	return failedStatus
}

func CalcTimeFailedBook(db *bun.DB, ctx context.Context, t time.Time, status string, bookId int64) (string, error) {
	statusList := Init()

	isFailed := hasFailed(statusList, status, t)

	if isFailed != "" {
		err := handleErrorBook(db, ctx, bookId, isFailed)
		if err != nil {
			fmt.Println("CalcTimeFailed error: ", err)
			return "", err
		}
		return isFailed, nil
	}
	return isFailed, nil
}

func CalcTimeFailedContent(db *bun.DB, ctx context.Context, t time.Time, status string, contentId int64) (string, error) {
	statusList := Init()

	isFailed := hasFailed(statusList, status, t)

	if isFailed != "" {
		err := handleErrorContent(db, ctx, contentId, isFailed)
		if err != nil {
			fmt.Println("CalcTimeFailed error: ", err)
			return "", err
		}
		return isFailed, nil
	}
	return isFailed, nil
}

func handleErrorBook(db *bun.DB, ctx context.Context, bookId int64, status string) error {
	err := updateBookStatus(db, ctx, "", bookId, status)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}

func handleErrorContent(db *bun.DB, ctx context.Context, contentId int64, status string) error {
	err := updateStatusContent(db, ctx, contentId, status)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}

type LongbookAI struct {
	bun.BaseModel `bun:"table:book"`

	Id         int64          `bun:"book_id"`
	UserId     int64          `bun:"user_id"` // 章节排序字段
	BookType   string         `bun:"column:type"`
	ChapterOut sql.NullString `bun:"chapter_outline"`
	Profile    sql.NullString `bun:"profile"`
	Status     sql.NullString `bun:"status"`
	Extra      sql.NullString `bun:"extra"`
	CreatedAt  time.Time      `bun:"create_at"`
	UpdatedAt  time.Time      `bun:"update_at"`
}

func updateBookStatus(db *bun.DB, ctx context.Context, userId string, bookId int64, status string) error {
	query := db.NewUpdate().Model(&LongbookAI{})

	if userId != "" {
		query = query.Where("user_id =?", userId)
	}

	_, err := query.Where("book_id =?", bookId).Set("status = ?", status).Exec(ctx)

	if err != nil {
		fmt.Println("UpdateBookStatus error: ", err)
		return err
	}

	return nil
}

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

func UpdateStatus(db *bun.DB, ctx context.Context, contentId int64, status string) error {
	_, err := db.NewUpdate().Model(&LongAIContent{}).
		Set("status = ?", status).
		Where("id = ?", contentId).
		Exec(ctx)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}

func updateStatusContent(db *bun.DB, ctx context.Context, contentId int64, status string) error {
	_, err := db.NewUpdate().Model(&LongAIContent{}).
		Set("status = ?", status).
		Where("id = ?", contentId).
		Exec(ctx)
	if err != nil {
		fmt.Println("UpdateExtraAndStatus error: ", err)
		return err
	}
	return nil
}

func IsGenerating(status sql.NullString) bool {
	statusList := Init()

	isGen := false

	for _, s := range statusList {
		if status.Valid {
			if s["status"] == status.String {
				isGen = true
				break
			}
		}
	}

	return isGen
}
