package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"writer_service_golang/util"

	"github.com/uptrace/bun"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type BookModel struct {
	conn  sqlx.SqlConn
	table string
}

type Book struct {
	bun.BaseModel `bun:"table:book"`
	Id            int64          `bun:"book_id,pk" db:"book_id"`
	Name          string         `bun:"name" db:"name"`
	UserId        string         `bun:"user_id" db:"user_id"`
	BookType      string         `bun:"type" db:"type" column:"type" default:"short"`
	Outline       sql.NullString `bun:"outline" db:"outline"`
	ChapterOut    sql.NullString `bun:"chapter_outline" db:"chapter_outline"`
	Profile       sql.NullString `bun:"profile" db:"profile"`
	Status        sql.NullString `bun:"status" db:"status"`
	Extra         sql.NullString `bun:"extra" db:"extra"`
	WordCount     int64          `bun:"word_count" db:"word_count"`         // 正文字数
	Discount      int64          `bun:"discount" db:"discount"`             // 优惠剩余字数
	PublishStatus string         `bun:"publish_status" db:"publish_status"` // 状态值：under_review 审核中 review_rejected 审核失败 published 发布成功
	Tags          sql.NullString `bun:"tags" db:"tags"`                     // 标签
	Cover         sql.NullString `bun:"cover" db:"cover"`                   // 封面图片链接
	Comments      sql.NullString `bun:"comments" db:"comments"`             // 备注 拒绝原因
	CreatedAt     time.Time      `bun:"create_at" db:"create_at"`
	UpdatedAt     time.Time      `bun:"update_at" db:"update_at"`
}

type BookDesc struct {
	Book
	Description sql.NullString `bun:"description" db:"description"`
}

type ChapterItem struct {
	Number  string `json:"Number"`  //第几章
	Title   string `json:"Title"`   //章节标题
	Summary string `json:"Summary"` //章纲
}

type PersonalProfile struct {
	Number        string `json:"Number"`
	Name          string `json:"Name"`
	Personality   string `json:"personality"`
	LanguageStyle string `json:"language_style"`
}

// NewBookModel 返回 BookModel
func NewBookModel(conn sqlx.SqlConn) *BookModel {
	return &BookModel{
		conn:  conn,
		table: "`book`",
	}
}

// Insert 插入新书籍
func (m *BookModel) Insert(ctx context.Context, data *Book) (sql.Result, error) {
	query := fmt.Sprintf("insert into %s (name, user_id, type, outline, chapter_outline, profile, create_at, update_at, extra, status) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", m.table)
	now := time.Now()
	data.CreatedAt = now
	data.UpdatedAt = now

	return m.conn.ExecCtx(ctx, query, data.Name, data.UserId, data.BookType, data.Outline, data.ChapterOut, data.Profile, data.CreatedAt, data.UpdatedAt, data.Extra, data.Status)
}

// FindOne 查询单个书籍
func (m *BookModel) FindOne(ctx context.Context, userID string, id int64) (*Book, error) {
	query := fmt.Sprintf("select * from %s where `user_id` = ? and `book_id` = ? limit 1", m.table)
	var resp Book
	err := m.conn.QueryRowCtx(ctx, &resp, query, userID, id)
	if err != nil {
		fmt.Println("FindOne error: ", err)
		return nil, util.ParseDBQueryError(err)
	}

	return &resp, nil
}

func (m *BookModel) FindOneNoUser(id int64) (*Book, error) {
	query := fmt.Sprintf("select * from %s where `book_id` = ? limit 1", m.table)
	var resp Book
	err := m.conn.QueryRow(&resp, query, id)
	if err != nil {
		fmt.Println("FindOne error: ", err)
		return nil, util.ParseDBQueryError(err)
	}

	return &resp, nil
}

// Update 更新书籍信息
func (m *BookModel) Update(ctx context.Context, data *Book) error {
	data.UpdatedAt = time.Now()
	query := fmt.Sprintf("update %s set name = ?, type = ?, outline = ?, chapter_outline = ?, profile = ?, update_at = ?, status = ?, extra = ?, word_count = ?, discount = ?, tags = ?, cover = ?, publish_status = ? where `book_id` = ?", m.table)

	extra := "{}"
	if data.Extra.Valid {
		extra = data.Extra.String
	}

	_, err := m.conn.ExecCtx(ctx, query, data.Name, data.BookType, data.Outline, data.ChapterOut, data.Profile, data.UpdatedAt, data.Status, extra, data.WordCount, data.Discount, data.Tags, data.Cover, data.PublishStatus, data.Id)
	return err
}

func (m *BookModel) UpdateOutline(ctx context.Context, bookID int64, outline string) error {
	query := fmt.Sprintf("update %s set outline = ? where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, outline, bookID)
	return err
}

func (m *BookModel) UpdateChapterOutline(ctx context.Context, bookID int64, chapterOutlineString string) error {
	query := fmt.Sprintf("update %s set chapter_outline = ? where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, chapterOutlineString, bookID)
	return err
}

func (m *BookModel) UpdateProfile(ctx context.Context, bookID int64, profile string) error {
	query := fmt.Sprintf("update %s set profile = ? where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, profile, bookID)
	return err
}

func (m *BookModel) UpdateChapterOutlineAndProfile(ctx context.Context, bookID int64, chapterOutline string, profile string) error {
	query := fmt.Sprintf("update %s set chapter_outline = ?, profile = ? where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, chapterOutline, profile, bookID)
	return err
}

// update discount
func (m *BookModel) UpdateDiscount(ctx context.Context, bookID int64, discount int64) error {
	query := fmt.Sprintf("update %s set discount = ? where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, discount, bookID)
	return err
}

// Delete 删除书籍
func (m *BookModel) Delete(ctx context.Context, id int64) error {
	query := fmt.Sprintf("delete from %s where `book_id` = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, id)
	return err
}

// FindPageBooks 查询分页的书籍列表
func (m *BookModel) FindPageBooks(ctx context.Context, userId string, next, pageSize int, tp string, page int, publishStatus string) (total int64, resp []*BookDesc, nextValue int, err error) {
	var query string
	var wherePublishStatus string

	// 处理发布状态筛选条件
	if publishStatus == "unpublished" {
		// 未发布：publish_status为空
		wherePublishStatus = " and (publish_status = '' or publish_status IS NULL)"
	} else if publishStatus == "published" {
		// 已发布：publish_status不为空
		wherePublishStatus = " and publish_status != '' and publish_status IS NOT NULL"
	}

	if page > 0 {
		// 构建总数查询
		var totalQuery string
		if tp != "" {
			totalQuery = fmt.Sprintf("select count(*) from %s where user_id = ? and type = ?%s", m.table, wherePublishStatus)
			err = m.conn.QueryRowCtx(ctx, &total, totalQuery, userId, tp)
		} else {
			totalQuery = fmt.Sprintf("select count(*) from %s where user_id = ?%s", m.table, wherePublishStatus)
			err = m.conn.QueryRowCtx(ctx, &total, totalQuery, userId)
		}
		if err != nil {
			return 0, nil, 0, util.ParseDBQueryError(err)
		}

		// 构建分页查询
		offset := (page - 1) * pageSize
		if tp != "" {
			query = fmt.Sprintf("select book.*, COALESCE(SUBSTRING(chapters.content, 1, 100), '') AS description from %s left join chapters on book.book_id = chapters.book_id and chapters.position = 1 where user_id = ? and type = ?%s order by book.update_at DESC limit ?, ?", m.table, wherePublishStatus)
			err = m.conn.QueryRowsCtx(ctx, &resp, query, userId, tp, offset, pageSize)
		} else {
			query = fmt.Sprintf("select book.*, COALESCE(SUBSTRING(chapters.content, 1, 100), '') AS description from %s left join chapters on book.book_id = chapters.book_id and chapters.position = 1 where user_id = ?%s order by book.update_at DESC limit ?, ?", m.table, wherePublishStatus)
			err = m.conn.QueryRowsCtx(ctx, &resp, query, userId, offset, pageSize)
		}
		return total, resp, 0, err
	}

	// 构建游标分页查询
	if tp != "" {
		query = fmt.Sprintf("select book.*, COALESCE(SUBSTRING(chapters.content, 1, 100), '') AS description from %s left join chapters on book.book_id = chapters.book_id and chapters.position = 1 where user_id = ? and book.book_id > ? and type = ?%s order by book.book_id limit ?", m.table, wherePublishStatus)
		err = m.conn.QueryRowsCtx(ctx, &resp, query, userId, next, tp, pageSize+1)
	} else {
		query = fmt.Sprintf("select book.*, COALESCE(SUBSTRING(chapters.content, 1, 100), '') AS description from %s left join chapters on book.book_id = chapters.book_id and chapters.position = 1 where user_id = ? and book.book_id > ?%s order by book.book_id limit ?", m.table, wherePublishStatus)
		err = m.conn.QueryRowsCtx(ctx, &resp, query, userId, next, pageSize+1)
	}

	if err != nil {
		return 0, nil, 0, util.ParseDBQueryError(err)
	}

	if len(resp) > pageSize {
		nextValue = int(resp[pageSize].Id)
		resp = resp[:pageSize]
	}

	return 0, resp, nextValue, nil
}

func (m *BookModel) MergeBooks(ctx context.Context, fromUser, toUser string) (err error) {
	if fromUser == toUser {
		return nil
	}
	update := "update book set user_id = ? where user_id = ?"
	_, err = m.conn.ExecCtx(ctx, update, toUser, fromUser)
	return
}

func (m *BookModel) GetBookCounts(ctx context.Context, userId string) (err error, count int64) {
	query := fmt.Sprintf("select count(*) as count from %s where `user_id` = ?", m.table)
	var resp struct {
		Count int64 `db:"count"`
	}
	err = m.conn.QueryRowCtx(ctx, &resp, query, userId)
	err = util.ParseDBQueryError(err)
	if err != nil {
		fmt.Println("GetBookCounts error: ", err)
		return nil, 0
	}
	return nil, resp.Count
}

// BookPublishUpdate 发布时更新的字段结构体
type BookPublishUpdate struct {
	Name          string         `bun:"name,omitempty"`
	Tags          sql.NullString `bun:"tags,omitempty"`
	Cover         sql.NullString `bun:"cover,omitempty"`
	PublishStatus string         `bun:"publish_status,omitempty"`
}

// UpdateBookPublish 更新书籍发布相关字段
func (m *BookModel) UpdateBookPublish(ctx context.Context, db *bun.DB, bookID int64, update *BookPublishUpdate) error {
	// 构建更新查询
	q := db.NewUpdate().Model((*Book)(nil)).Where("book_id = ?", bookID)

	// 显式设置每个字段
	if update.Name != "" {
		q = q.Set("name = ?", update.Name)
	}
	if update.Tags.Valid {
		q = q.Set("tags = ?", update.Tags)
	}
	if update.Cover.Valid {
		q = q.Set("cover = ?", update.Cover)
	}
	if update.PublishStatus != "" {
		q = q.Set("publish_status = ?", update.PublishStatus)
	}

	q = q.Set("update_at = ?", time.Now())

	// 执行更新
	_, err := q.Exec(ctx)
	return err
}

// UpdateBookPublishStatusAndComments 更新书籍的发布状态和备注信息
func (m *BookModel) UpdateBookPublishStatusAndComments(ctx context.Context, db *bun.DB, bookID int64, publishStatus string, comments string) error {
	_, err := db.NewUpdate().
		Model((*Book)(nil)).
		Set("publish_status = ?", publishStatus).
		Set("comments = ?", comments).
		Set("update_at = ?", time.Now()).
		Where("book_id = ?", bookID).
		Exec(ctx)
	return err
}

// GetBookStatusCounts 使用bun库查询不同发布状态的书籍数量
func (m *BookModel) GetBookStatusCounts(ctx context.Context, db *bun.DB, userId string, tp string) (unpublishedCount, publishedCount, totalCount int, err error) {
	// 构建基础查询条件
	query := db.NewSelect().Model((*Book)(nil)).Where("user_id = ?", userId)

	// 如果指定了书籍类型，添加类型筛选条件
	if tp != "" {
		query = query.Where("type = ?", tp)
	}

	// 查询总数（不考虑发布状态）
	totalCount, err = query.Count(ctx)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to count total books: %w", err)
	}

	// 查询未发布数量（status为空或NULL）
	unpublishedCount, err = query.Where("publish_status = '' OR publish_status IS NULL").Count(ctx)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to count unpublished books: %w", err)
	}

	publishQuery := db.NewSelect().Model((*Book)(nil)).Where("user_id = ?", userId)
	// 如果指定了书籍类型，添加类型筛选条件
	if tp != "" {
		publishQuery = publishQuery.Where("type = ?", tp)
	}
	// 查询已发布数量（status不为空且不为NULL）
	publishedCount, err = publishQuery.Where("publish_status != '' AND publish_status IS NOT NULL").Count(ctx)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("failed to count published books: %w", err)
	}

	return unpublishedCount, publishedCount, totalCount, nil
}

func (m *BookModel) UpdateBookWordCount(ctx context.Context, db *bun.DB, bookID int64) error {
	// 查询所有章节的字数总和
	var totalWordCount int64
	err := db.NewSelect().
		Model((*Chapter)(nil)).
		ColumnExpr("COALESCE(SUM(word_count), 0) as total_word_count").
		Where("book_id = ?", bookID).
		Scan(ctx, &totalWordCount)
	if err != nil {
		return fmt.Errorf("failed to calculate total word count: %w", err)
	}

	// 更新书籍的总字数和更新时间
	_, err = db.NewUpdate().
		Model((*Book)(nil)).
		Set("word_count = ?", totalWordCount).
		Set("update_at = ?", time.Now()).
		Where("book_id = ?", bookID).
		Exec(ctx)

	return err
}

func (m *BookModel) UpdateTime(ctx context.Context, bookId int64) (time.Time, error) {
	updatedAt := time.Now()
	query := fmt.Sprintf("update %s set update_at = ? where `book_id` = ?", m.table)

	_, err := m.conn.ExecCtx(ctx, query, updatedAt, bookId)
	return updatedAt, err
}

func (m *BookModel) UpdateExtra(ctx context.Context, bookID int64, extra string, status string) error {
	updatedAt := time.Now()
	query := fmt.Sprintf("update %s set extra = ?, update_at = ?, status = ? where `book_id` = ?", m.table)
	_, err := m.conn.Exec(query, extra, updatedAt, status, bookID)
	return err
}

func (m *BookModel) UpdateExtraAndWordCount(ctx context.Context, bookID int64, extra string, wordCount, discount int64) error {
	updatedAt := time.Now()
	query := fmt.Sprintf("update %s set extra = ?, update_at = ?, word_count = ?, discount = ? where `book_id` = ?", m.table)
	_, err := m.conn.Exec(query, extra, updatedAt, wordCount, discount, bookID)
	return err
}

func (m *BookModel) UpdateStatus(ctx context.Context, bookID int64, status string) error {
	updatedAt := time.Now()
	query := fmt.Sprintf("update %s set update_at = ?, status = ? where `book_id` = ?", m.table)
	_, err := m.conn.Exec(query, updatedAt, status, bookID)
	return err
}

// ImportBookParams 导入书籍的参数
// ChapterInput 表示导入时的章节数据
type ChapterInput struct {
	Title       string // 章节标题
	Content     string // 章节内容
	RichContent string // 富文本章节内容
	Position    int64  // 章节顺序
	WordCount   int64  // 章节字数
}

type ImportBookParams struct {
	Name      string         // 书籍名称
	UserId    string         // 用户ID
	BookType  string         // 书籍类型
	Chapters  []ChapterInput // 预处理好的章节数据
	WordCount int64          // 书籍总字数
	Tags      string         // 标签（JSON字符串）
	Cover     string         // 封面图片链接
}

// ImportBook 导入书籍，使用预处理好的章节数据
func (m *BookModel) ImportBook(ctx context.Context, db *bun.DB, params ImportBookParams) (*Book, error) {

	// 检查章节数据
	if len(params.Chapters) == 0 {
		return nil, errors.New("章节数据不能为空")
	}

	// 创建书籍和章节的事务
	var book *Book
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// 1. 创建书籍
		book = &Book{
			Name:      params.Name,
			UserId:    params.UserId,
			BookType:  params.BookType,
			WordCount: params.WordCount,
			Extra:     sql.NullString{String: "{}", Valid: true},
			Tags:      sql.NullString{String: params.Tags, Valid: params.Tags != ""},
			Cover:     sql.NullString{String: params.Cover, Valid: params.Cover != ""},
		}

		now := time.Now()
		book.CreatedAt = now
		book.UpdatedAt = now

		// 插入书籍
		result, err := tx.NewInsert().Model(book).Exec(ctx)
		if err != nil {
			return fmt.Errorf("failed to insert book: %w", err)
		}

		// 获取插入的书籍ID
		bookId, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("failed to get last insert id: %w", err)
		}
		book.Id = bookId

		// 2. 插入预处理好的章节数据
		for i, chapterInput := range params.Chapters {
			// 创建章节
			chapter := &Chapter{
				BookId:      bookId,
				Position:    chapterInput.Position,
				Title:       chapterInput.Title,
				Content:     sql.NullString{String: chapterInput.Content, Valid: true},
				RichContent: sql.NullString{String: chapterInput.RichContent, Valid: true},
				WordCount:   chapterInput.WordCount,
				CreatedAt:   now,
				UpdatedAt:   now,
			}

			// 插入章节
			_, err = tx.NewInsert().Model(chapter).Exec(ctx)
			if err != nil {
				return fmt.Errorf("failed to insert chapter %d: %w", i+1, err)
			}
		}

		return nil
	})

	return book, err
}
