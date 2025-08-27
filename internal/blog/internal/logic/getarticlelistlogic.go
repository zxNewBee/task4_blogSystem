package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetArticleListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetArticleListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleListLogic {
	return &GetArticleListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetArticleListLogic) GetArticleList(in *blog.GetArticleListReq) (*blog.GetArticleListResp, error) {
	articles, total, err := l.svcCtx.ArticleModel.FindList(int64(in.Page), int64(in.PageSize), "", nil)
	if err != nil {
		return &blog.GetArticleListResp{
			Articles: []*blog.GetArticleResp{},
			Total:    0,
		}, nil
	}

	var articleList []*blog.GetArticleResp
	for _, article := range articles {
		articleList = append(articleList, &blog.GetArticleResp{
			ArticleId: article.ID,
			UserId:    article.UserID,
			Title:     article.Title,
			Content:   article.Content,
			CreatedAt: article.CreatedAt.Unix(),
			UpdatedAt: article.UpdatedAt.Unix(),
		})
	}

	return &blog.GetArticleListResp{
		Articles: articleList,
		Total:    total,
	}, nil
}
