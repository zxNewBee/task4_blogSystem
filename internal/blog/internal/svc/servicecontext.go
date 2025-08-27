package svc

import (
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/config"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config       config.Config
	ArticleModel model.ArticleModel
	CommentModel model.CommentModel
	UserRpc      zrpc.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MySQL.DataSource)

	return &ServiceContext{
		Config:       c,
		ArticleModel: model.NewArticleModel(conn),
		CommentModel: model.NewCommentModel(conn),
		UserRpc:      zrpc.MustNewClient(c.UserRpc),
	}
}
