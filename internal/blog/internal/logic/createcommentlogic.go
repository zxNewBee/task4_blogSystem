package logic

import (
	"context"
	"time"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/model"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCommentLogic {
	return &CreateCommentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateCommentLogic) CreateComment(in *blog.CreateCommentReq) (*blog.CreateCommentResp, error) {
	now := time.Now()

	newComment := &model.Comment{
		ArticleID: in.ArticleId,
		UserID:    in.UserId,
		Content:   in.Content,
		ParentID:  0, // 默认父评论ID为0
		CreatedAt: now,
		UpdatedAt: now,
	}

	err := l.svcCtx.CommentModel.Create(newComment)
	if err != nil {
		return &blog.CreateCommentResp{
			CommentId: 0,
			Message:   "创建评论失败: " + err.Error(),
		}, nil
	}

	return &blog.CreateCommentResp{
		CommentId: newComment.ID,
		Message:   "创建评论成功",
	}, nil
}
