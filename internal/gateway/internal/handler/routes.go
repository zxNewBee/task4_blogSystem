package handler

import (
	"net/http"

	"GoProject/task4_blogSysytem_go-zero_study2/internal/gateway/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		[]rest.Route{
			// 用户相关路由
			{
				Method:  http.MethodPost,
				Path:    "/api/user/register",
				Handler: UserRegisterHandler(serverCtx),
			},
			{
				Method:  http.MethodPost,
				Path:    "/api/user/login",
				Handler: UserLoginHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/user/info",
				Handler: UserInfoHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/api/user/info",
				Handler: UpdateUserInfoHandler(serverCtx),
			},
			// 文章相关路由
			{
				Method:  http.MethodPost,
				Path:    "/api/article",
				Handler: CreateArticleHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/article/:id",
				Handler: GetArticleHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/articles",
				Handler: GetArticleListHandler(serverCtx),
			},
			{
				Method:  http.MethodPut,
				Path:    "/api/article/:id",
				Handler: UpdateArticleHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/api/article/:id",
				Handler: DeleteArticleHandler(serverCtx),
			},
			// 评论相关路由
			{
				Method:  http.MethodPost,
				Path:    "/api/comment",
				Handler: CreateCommentHandler(serverCtx),
			},
			{
				Method:  http.MethodGet,
				Path:    "/api/article/:id/comments",
				Handler: GetCommentListHandler(serverCtx),
			},
			{
				Method:  http.MethodDelete,
				Path:    "/api/comment/:id",
				Handler: DeleteCommentHandler(serverCtx),
			},
		},
	)
}
