package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateArticleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateArticleLogic {
	return &UpdateArticleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateArticleLogic) UpdateArticle(in *blog.UpdateArticleReq) (*blog.UpdateArticleResp, error) {
	// 查找文章
	article, err := l.svcCtx.ArticleModel.FindByID(in.ArticleId)
	if err != nil {
		return &blog.UpdateArticleResp{
			Message: "文章不存在",
		}, nil
	}

	// 更新文章信息
	article.Title = in.Title
	article.Content = in.Content

	err = l.svcCtx.ArticleModel.Update(article)
	if err != nil {
		return &blog.UpdateArticleResp{
			Message: "更新失败: " + err.Error(),
		}, nil
	}

	return &blog.UpdateArticleResp{
		Message: "更新成功",
	}, nil
}
