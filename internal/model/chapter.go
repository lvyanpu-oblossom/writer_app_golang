package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"writer_service_golang/util"

	"github.com/uptrace/bun"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ChapterModel struct {
	conn  sqlx.SqlConn
	table string
	db    *bun.DB
}

type Chapter struct {
	Id          int64          `bun:"chapter_id" db:"chapter_id"`
	Position    int64          `bun:"position" db:"position"` // 章节排序字段
	BookId      int64          `bun:"book_id" db:"book_id"`
	Title       string         `bun:"title" db:"title"`
	Content     sql.NullString `bun:"content" db:"content"`
	WordCount   int64          `bun:"word_count" db:"word_count"`
	CreatedAt   time.Time      `bun:"create_at" db:"create_at"`
	UpdatedAt   time.Time      `bun:"update_at" db:"update_at"`
	RichContent sql.NullString `bun:"rich_content" db:"rich_content"`
}

type ChapterNoContent struct {
	Id        int64     `db:"chapter_id"`
	Position  int64     `db:"position"` // 章节排序字段
	BookId    int64     `db:"book_id"`
	Title     string    `db:"title"`
	WordCount int64     `db:"word_count"`
	CreatedAt time.Time `db:"create_at"`
	UpdatedAt time.Time `db:"update_at"`
}

// NewChapterModel 返回 ChapterModel
func NewChapterModel(conn sqlx.SqlConn, db *bun.DB) *ChapterModel {
	return &ChapterModel{
		conn:  conn,
		table: "`chapters`",
		db:    db,
	}
}

// Insert 插入新章节
func (m *ChapterModel) Insert(ctx context.Context, data *Chapter) (sql.Result, error) {
	// 插入前获取当前最大的排序索引
	if data.Position <= 0 {
		var result struct {
			MaxPosition sql.NullInt64 `db:"max_position"`
		}

		query := fmt.Sprintf("select max(position) as max_position from %s where book_id = ?", m.table)
		err := m.conn.QueryRowCtx(ctx, &result, query, data.BookId)
		if err != nil && !errors.Is(err, sqlx.ErrNotFound) {
			return nil, err
		}

		if result.MaxPosition.Valid {
			data.Position = result.MaxPosition.Int64 + 1
		} else {
			data.Position = int64(1) // 首个章节
		}
	}

	richContent := ""
	if data.RichContent.Valid {
		richContent = data.RichContent.String
	}

	query := fmt.Sprintf("insert into %s (book_id, title, content, rich_content, position, word_count, create_at, update_at) values (?, ?, ?, ?, ?, ?, ?, ?)", m.table)
	now := time.Now()
	data.CreatedAt = now
	data.UpdatedAt = now

	return m.conn.ExecCtx(ctx, query, data.BookId, data.Title, data.Content, richContent, data.Position, data.WordCount, data.CreatedAt, data.UpdatedAt)
}

// FindOne 查询单个章节
func (m *ChapterModel) FindOne(ctx context.Context, id int64) (*Chapter, error) {
	query := fmt.Sprintf("select * from %s where `chapter_id` = ? limit 1", m.table)
	var resp Chapter
	err := m.conn.QueryRowCtx(ctx, &resp, query, id)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	return &resp, nil
}

// Update 更新章节信息
func (m *ChapterModel) Update(ctx context.Context, data *Chapter) error {
	data.UpdatedAt = time.Now()
	query := fmt.Sprintf("update %s set title = ?, content = ?, word_count = ?, update_at = ?, rich_content = ? where `chapter_id` = ?", m.table)

	_, err := m.conn.ExecCtx(ctx, query, data.Title, data.Content, data.WordCount, data.UpdatedAt, data.RichContent, data.Id)
	return err
}

func (m *ChapterModel) UpdateChapterContent(ctx context.Context, data *Chapter) error {
	data.UpdatedAt = time.Now()
	query := fmt.Sprintf("update %s set content = ?, word_count = ?, update_at = ? where `chapter_id` = ?", m.table)

	_, err := m.conn.ExecCtx(ctx, query, data.Content, data.WordCount, data.UpdatedAt, data.Id)
	return err
}

// Delete 删除章节
func (m *ChapterModel) Delete(ctx context.Context, id int64, bookId int64) error {
	query := fmt.Sprintf("delete from %s where `book_id` = ? and `chapter_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, bookId, id)
	return err
}

func (m *ChapterModel) DeleteByBookId(ctx context.Context, bookId int64) error {
	query := fmt.Sprintf("delete from %s where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, bookId)
	return err
}

// FindChaptersByBookId 获取书籍的所有章节
func (m *ChapterModel) FindChaptersByBookId(ctx context.Context, bookId int64, withContent bool) ([]*Chapter, error) {
	var resp []*Chapter
	query := m.db.NewSelect().Model(&resp).Where("book_id = ?", bookId).Order("position")
	if withContent {
		query = query.ColumnExpr("chapter_id, book_id, title, position, word_count, create_at, update_at, rich_content, content")
	} else {
		query = query.ColumnExpr("chapter_id, book_id, title, position, word_count, create_at, update_at, rich_content")
	}
	err := query.Scan(ctx)
	if err != nil {
		return nil, util.ParseDBQueryError(err)
	}

	return resp, nil
}

// UpdateChaptersOrder 更新章节排序
func (m *ChapterModel) UpdateChaptersOrder(ctx context.Context, bookId int64, chapterIds []int64) error {
	return m.conn.TransactCtx(ctx, func(ctx context.Context, session sqlx.Session) error {
		// 如果没有章节需要调整，直接返回
		if len(chapterIds) == 0 {
			return nil
		}

		// 构建 IN 查询的章节ID参数
		chapterIdsStr := make([]string, 0, len(chapterIds))
		chapterIdsArgs := make([]interface{}, 0, len(chapterIds)+1)
		chapterIdsArgs = append(chapterIdsArgs, bookId)

		for _, id := range chapterIds {
			chapterIdsStr = append(chapterIdsStr, "?")
			chapterIdsArgs = append(chapterIdsArgs, id)
		}

		// 不获取最小值，直接从1开始更新
		// var minPosition int
		// query := fmt.Sprintf("SELECT MIN(position) FROM %s WHERE book_id = ? AND chapter_id IN (%s)",
		// 	m.table,
		// 	strings.Join(chapterIdsStr, ","))

		// err := session.QueryRowCtx(ctx, &minPosition, query, chapterIdsArgs...)
		// if err != nil {
		// 	return err
		// }

		// 从最小位置开始，依次更新章节顺序
		now := time.Now()

		// 批量构建更新语句，减少数据库交互次数
		var updateArgs []interface{}
		var placeholders []string

		for i, chapterId := range chapterIds {
			newPosition := 1 + i
			placeholders = append(placeholders, "(?, ?, ?, ?)")
			updateArgs = append(updateArgs, chapterId, newPosition, now, bookId)
		}

		if len(placeholders) > 0 {
			// 使用 CASE WHEN 语法构建高效的批量更新
			updateQuery := fmt.Sprintf(`
				UPDATE %s SET 
					position = CASE chapter_id 
						%s
					END,
					update_at = ?
				WHERE chapter_id IN (%s) AND book_id = ?`,
				m.table,
				buildPositionCaseWhen(chapterIds),
				buildInPlaceholders(len(chapterIds)))

			// 构建更新参数
			updateParams := make([]interface{}, 0, len(chapterIds)*3+2)
			// 添加 CASE WHEN 的参数
			for i, id := range chapterIds {
				updateParams = append(updateParams, id, 1+i)
			}
			// 添加 update_at 参数
			updateParams = append(updateParams, now)
			// 添加 IN 查询的参数
			for _, id := range chapterIds {
				updateParams = append(updateParams, id)
			}
			// 添加 book_id 参数
			updateParams = append(updateParams, bookId)

			_, err := session.ExecCtx(ctx, updateQuery, updateParams...)
			if err != nil {
				return err
			}
		}

		return nil
	})
}

// buildPositionCaseWhen 构建 CASE WHEN 语句
func buildPositionCaseWhen(ids []int64) string {
	var cases []string
	for range ids {
		cases = append(cases, fmt.Sprintf("WHEN ? THEN ?"))
	}
	return strings.Join(cases, " ")
}

// buildInPlaceholders 构建 IN 查询占位符
func buildInPlaceholders(count int) string {
	placeholders := make([]string, count)
	for i := 0; i < count; i++ {
		placeholders[i] = "?"
	}
	return strings.Join(placeholders, ",")
}
