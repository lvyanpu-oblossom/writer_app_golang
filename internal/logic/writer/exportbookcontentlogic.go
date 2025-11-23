package writer

import (
	"context"
	"strings"

	"writer_service_golang/internal/config"
	"writer_service_golang/internal/middleware"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExportBookContentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewExportBookContentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExportBookContentLogic {
	return &ExportBookContentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExportBookContentLogic) ExportBookContent(req *types.GetBookContentReq) (content []byte, filename string, err error) {
	userID := middleware.GetUserID(l.ctx)

	// 验证书籍是否存在且属于当前用户
	book, err := l.svcCtx.BookModel.FindOne(l.ctx, userID, req.BookId)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindOne error: %v", err)
		return nil, "", err
	}
	if book == nil {
		return nil, "", config.ErrorBookNotFound
	}

	// 获取书籍的所有章节
	chapters, err := l.svcCtx.ChapterModel.FindChaptersByBookId(l.ctx, req.BookId, true)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("FindChaptersByBookId error: %v", err)
		return nil, "", err
	}

	// 构建内容字符串
	var contentBuilder strings.Builder

	// 添加书籍标题
	contentBuilder.WriteString(book.Name)
	contentBuilder.WriteString("\n\n")

	for i, chapter := range chapters {
		// 添加章节标题
		contentBuilder.WriteString(chapter.Title)
		contentBuilder.WriteString("\n") // 章节标题与正文之间一个换行

		// 添加章节内容
		if chapter.Content.Valid && chapter.Content.String != "" {
			contentBuilder.WriteString(chapter.Content.String)
		}

		// 如果不是最后一个章节，添加两个换行分隔章节
		if i < len(chapters)-1 {
			contentBuilder.WriteString("\n\n")
		}
	}

	// 生成文件名
	filename = book.Name + ".doc"
	// 替换文件名中的非法字符
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")
	filename = strings.ReplaceAll(filename, ":", "_")
	filename = strings.ReplaceAll(filename, "*", "_")
	filename = strings.ReplaceAll(filename, "?", "_")
	filename = strings.ReplaceAll(filename, "\"", "_")
	filename = strings.ReplaceAll(filename, "<", "_")
	filename = strings.ReplaceAll(filename, ">", "_")
	filename = strings.ReplaceAll(filename, "|", "_")

	// 转换为字节数组
	content = []byte(contentBuilder.String())

	return content, filename, nil
}
