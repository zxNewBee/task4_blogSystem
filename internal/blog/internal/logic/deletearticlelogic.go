package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteArticleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteArticleLogic {
	return &DeleteArticleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DeleteArticleLogic) DeleteArticle(in *blog.DeleteArticleReq) (*blog.DeleteArticleResp, error) {
	err := l.svcCtx.ArticleModel.Delete(in.ArticleId)
	if err != nil {
		return &blog.DeleteArticleResp{
			Message: "删除失败: " + err.Error(),
		}, nil
	}

	return &blog.DeleteArticleResp{
		Message: "删除成功",
	}, nil
}
