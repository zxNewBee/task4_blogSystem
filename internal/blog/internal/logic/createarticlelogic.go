package logic

import (
	"context"
	"fmt"
	"strings"
	"time"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/model"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateArticleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateArticleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateArticleLogic {
	return &CreateArticleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateArticleLogic) CreateArticle(in *blog.CreateArticleReq) (*blog.CreateArticleResp, error) {
	now := time.Now()
	fmt.Println("=== DEBUG: Entering CreateArticle ===")
	fmt.Printf("DEBUG: Input data - UserId: %d, Title: %s, Content length: %d\n", in.UserId, in.Title, len(in.Content))

	// 创建文章摘要（简单截取前100个字符）
	summary := in.Content
	if len(summary) > 100 {
		summary = summary[:100] + "..."
	}

	// 如果请求中提供了summary，则使用请求中的summary
	if in.Summary != nil && *in.Summary != "" {
		summary = *in.Summary
	}
	fmt.Printf("DEBUG: Generated summary: %s\n", summary)

	// 处理tags字段
	tagsStr := ""
	if len(in.Tags) > 0 {
		tagsStr = strings.Join(in.Tags, ",")
	}

	newArticle := &model.Article{
		UserID:       in.UserId,
		Title:        in.Title,
		Content:      in.Content,
		Summary:      summary,
		Tags:         tagsStr,
		ViewCount:    0,
		LikeCount:    0,
		CommentCount: 0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	fmt.Printf("DEBUG: Created article object: %+v\n", newArticle)

	fmt.Println("DEBUG: Attempting to create article in database...")
	err := l.svcCtx.ArticleModel.Create(newArticle)
	if err != nil {
		fmt.Printf("DEBUG: Database error: %v\n", err)
		return &blog.CreateArticleResp{
			ArticleId: 0,
			Message:   "failed create article: " + err.Error(),
		}, nil
	}

	fmt.Printf("DEBUG: Article created successfully with ID: %d\n", newArticle.ID)
	return &blog.CreateArticleResp{
		ArticleId: newArticle.ID,
		Message:   "create artical success",
	}, nil
}
