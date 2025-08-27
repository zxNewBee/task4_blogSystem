package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetArticleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetArticleLogic {
	return &GetArticleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetArticleLogic) GetArticle(in *blog.GetArticleReq) (*blog.GetArticleResp, error) {
	article, err := l.svcCtx.ArticleModel.FindByID(in.ArticleId)
	if err != nil {
		return &blog.GetArticleResp{
			ArticleId: 0,
		}, nil
	}

	// 增加浏览次数
	l.svcCtx.ArticleModel.IncrementViewCount(in.ArticleId)

	return &blog.GetArticleResp{
		ArticleId: article.ID,
		UserId:    article.UserID,
		Title:     article.Title,
		Content:   article.Content,
		CreatedAt: article.CreatedAt.Unix(),
		UpdatedAt: article.UpdatedAt.Unix(),
	}, nil
}
