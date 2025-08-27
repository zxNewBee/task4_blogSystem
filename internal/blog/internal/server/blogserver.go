package server

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/logic"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"
)

type BlogServer struct {
	svcCtx *svc.ServiceContext
	blog.UnimplementedBlogServer
}

func NewBlogServer(svcCtx *svc.ServiceContext) *BlogServer {
	return &BlogServer{
		svcCtx: svcCtx,
	}
}

func (s *BlogServer) CreateArticle(ctx context.Context, in *blog.CreateArticleReq) (*blog.CreateArticleResp, error) {
	l := logic.NewCreateArticleLogic(ctx, s.svcCtx)
	return l.CreateArticle(in)
}

func (s *BlogServer) GetArticle(ctx context.Context, in *blog.GetArticleReq) (*blog.GetArticleResp, error) {
	l := logic.NewGetArticleLogic(ctx, s.svcCtx)
	return l.GetArticle(in)
}

func (s *BlogServer) GetArticleList(ctx context.Context, in *blog.GetArticleListReq) (*blog.GetArticleListResp, error) {
	l := logic.NewGetArticleListLogic(ctx, s.svcCtx)
	return l.GetArticleList(in)
}

func (s *BlogServer) UpdateArticle(ctx context.Context, in *blog.UpdateArticleReq) (*blog.UpdateArticleResp, error) {
	l := logic.NewUpdateArticleLogic(ctx, s.svcCtx)
	return l.UpdateArticle(in)
}

func (s *BlogServer) DeleteArticle(ctx context.Context, in *blog.DeleteArticleReq) (*blog.DeleteArticleResp, error) {
	l := logic.NewDeleteArticleLogic(ctx, s.svcCtx)
	return l.DeleteArticle(in)
}

func (s *BlogServer) CreateComment(ctx context.Context, in *blog.CreateCommentReq) (*blog.CreateCommentResp, error) {
	l := logic.NewCreateCommentLogic(ctx, s.svcCtx)
	return l.CreateComment(in)
}

func (s *BlogServer) GetCommentList(ctx context.Context, in *blog.GetCommentListReq) (*blog.GetCommentListResp, error) {
	l := logic.NewGetCommentListLogic(ctx, s.svcCtx)
	return l.GetCommentList(in)
}

func (s *BlogServer) DeleteComment(ctx context.Context, in *blog.DeleteCommentReq) (*blog.DeleteCommentResp, error) {
	l := logic.NewDeleteCommentLogic(ctx, s.svcCtx)
	return l.DeleteComment(in)
}
