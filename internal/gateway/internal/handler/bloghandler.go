package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/gateway/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateArticleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req blog.CreateArticleReq
		if err := httpx.Parse(r, &req); err != nil {
			fmt.Println("parse error")
			httpx.Error(w, err)
			return
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.CreateArticle(context.Background(), &req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func GetArticleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 从URL路径中提取ID
		path := r.URL.Path
		parts := strings.Split(path, "/")
		if len(parts) < 4 {
			httpx.Error(w, fmt.Errorf("invalid path"))
			return
		}

		idStr := parts[3] // /api/article/:id 中的id
		if idStr == "" {
			httpx.Error(w, fmt.Errorf("missing id parameter"))
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, fmt.Errorf("invalid id parameter"))
			return
		}

		req := &blog.GetArticleReq{
			ArticleId: id,
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.GetArticle(context.Background(), req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func GetArticleListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pageStr := r.URL.Query().Get("page")
		pageSizeStr := r.URL.Query().Get("page_size")

		page := int64(1)
		pageSize := int64(10)
		keyword := ""

		if pageStr != "" {
			if p, err := strconv.ParseInt(pageStr, 10, 64); err == nil {
				page = p
			}
		}

		if pageSizeStr != "" {
			if ps, err := strconv.ParseInt(pageSizeStr, 10, 64); err == nil {
				pageSize = ps
			}
		}

		req := &blog.GetArticleListReq{
			Page:     page,
			PageSize: pageSize,
			Keyword:  keyword,
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.GetArticleList(context.Background(), req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func UpdateArticleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			httpx.Error(w, fmt.Errorf("missing id parameter"))
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, fmt.Errorf("invalid id parameter"))
			return
		}

		var req blog.UpdateArticleReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}
		req.ArticleId = id

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.UpdateArticle(context.Background(), &req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func DeleteArticleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		if idStr == "" {
			httpx.Error(w, fmt.Errorf("missing id parameter"))
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, fmt.Errorf("invalid id parameter"))
			return
		}

		req := &blog.DeleteArticleReq{
			ArticleId: id,
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.DeleteArticle(context.Background(), req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func CreateCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req blog.CreateCommentReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.CreateComment(context.Background(), &req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func GetCommentListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 从URL路径中提取ID
		path := r.URL.Path
		parts := strings.Split(path, "/")
		if len(parts) < 5 {
			httpx.Error(w, fmt.Errorf("invalid path"))
			return
		}

		idStr := parts[3] // /api/article/:id/comments 中的id
		if idStr == "" {
			httpx.Error(w, fmt.Errorf("missing id parameter"))
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, fmt.Errorf("invalid id parameter"))
			return
		}

		pageStr := r.URL.Query().Get("page")
		pageSizeStr := r.URL.Query().Get("page_size")

		page := int64(1)
		pageSize := int64(10)

		if pageStr != "" {
			if p, err := strconv.ParseInt(pageStr, 10, 64); err == nil {
				page = p
			}
		}

		if pageSizeStr != "" {
			if ps, err := strconv.ParseInt(pageSizeStr, 10, 64); err == nil {
				pageSize = ps
			}
		}

		req := &blog.GetCommentListReq{
			ArticleId: id,
			Page:      page,
			PageSize:  pageSize,
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.GetCommentList(context.Background(), req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func DeleteCommentHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 从URL路径中提取ID
		path := r.URL.Path
		parts := strings.Split(path, "/")
		if len(parts) < 4 {
			httpx.Error(w, fmt.Errorf("invalid path"))
			return
		}

		idStr := parts[3] // /api/comment/:id 中的id
		if idStr == "" {
			httpx.Error(w, fmt.Errorf("missing id parameter"))
			return
		}

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, fmt.Errorf("invalid id parameter"))
			return
		}

		req := &blog.DeleteCommentReq{
			CommentId: id,
		}

		// 创建博客服务客户端
		blogClient := blog.NewBlogClient(svcCtx.BlogRpc.Conn())
		resp, err := blogClient.DeleteComment(context.Background(), req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}
