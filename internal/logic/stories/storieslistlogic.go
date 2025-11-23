package stories

import (
	"context"
	zhizhiclient "writer_service_golang/internal/lib/zhizhi_client"
	"writer_service_golang/internal/svc"
	"writer_service_golang/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type StoriesListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewStoriesListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *StoriesListLogic {
	return &StoriesListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *StoriesListLogic) StoriesList(req *types.StoriesListReq) (resp *types.StoriesListResp, err error) {
	// 构建请求参数
	publishReq := &zhizhiclient.StoryListReq{
		Name:   req.Name,
		Status: "",
		Page:   req.Page,
		Limit:  req.Limit,
	}

	zhizhiList, err := l.svcCtx.ZhiZhiClient.StoryPublishList(publishReq, l.ctx)
	if err != nil {
		l.Logger.Errorf("StoryPublishList error: %v", err)
		return nil, err
	}

	publishRsp := zhizhiList.Data

	// 初始化响应
	resp = &types.StoriesListResp{
		Total: publishRsp.Total,
		Data:  make([]types.StoryItem, 0, len(publishRsp.Data)),
	}

	// 转换数据
	for _, item := range publishRsp.Data {

		// 转换数据结构
		storyItem := types.StoryItem{
			Id:        item.Id,
			Name:      item.Name,
			Cover:     item.Cover,
			Tags:      item.Tags,
			Author:    item.Author,
			CreatedAt: item.CreatedAt,
			UpdatedAt: item.UpdatedAt,
			//Status:       item.Status,
			//BookType:     item.BookType,
			Source: item.Source,
			//Extra:        item.Extra,
			WordsCount:   item.WordsCount,
			ChapterCount: item.ChapterCount,
		}

		resp.Data = append(resp.Data, storyItem)
	}

	return resp, nil
}
