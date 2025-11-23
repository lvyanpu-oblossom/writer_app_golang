package writer

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateBookLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改作品信息
func NewUpdateBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBookLogic {
	return &UpdateBookLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateBookLogic) UpdateBook(req *types.UpdateBookReq) (resp *types.WriterEmptyResp, err error) {
	// 获取书籍ID
	bookId, err := strconv.ParseInt(req.BookId, 10, 64)
	if err != nil {
		return nil, err
	}

	// 查询书籍是否存在
	userID := middleware.GetUserID(l.ctx)
	book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, bookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
		return nil, err
	}
	if book == nil {
		return nil, config.ErrorBookNotFound
	}

	// 更新书籍信息
	if req.Name != "" {
		book.Name = req.Name
	}

	if req.Extra != nil {
		if req.Extra["section_outline"] != nil {
			sc, err := json.Marshal(req.Extra["section_outline"])
			if err != nil {
				logx.WithContext(l.ctx).Errorf("Marshal error: %v", err)
				return nil, err
			}
			book.ChapterOut = sql.NullString{
				String: string(sc),
				Valid:  true,
			}

			delete(req.Extra, "section_outline")
		}

		extra, err := json.Marshal(req.Extra)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("Marshal error: %v", err)
			return nil, err
		}

		book.Extra = sql.NullString{
			String: string(extra),
			Valid:  true,
		}
	}

	// 更新标签
	if req.Tags != nil {
		tagsJSON, err := json.Marshal(req.Tags)
		if err != nil {
			logx.WithContext(l.ctx).Errorf("Marshal tags error: %v", err)
			return nil, err
		}
		book.Tags = sql.NullString{
			String: string(tagsJSON),
			Valid:  true,
		}
	}

	// 更新封面
	if req.Cover != "" {
		book.Cover = sql.NullString{
			String: req.Cover,
			Valid:  true,
		}
	}

	// 更新数据库
	err = l.svcCtx.BookModel.Update(l.ctx, book)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("Update book error: %v", err)
		return nil, err
	}

	// 返回空响应
	return &types.WriterEmptyResp{}, nil
}
