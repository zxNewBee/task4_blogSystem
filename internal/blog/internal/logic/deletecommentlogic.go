package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCommentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteCommentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCommentLogic {
	return &DeleteCommentLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DeleteCommentLogic) DeleteComment(in *blog.DeleteCommentReq) (*blog.DeleteCommentResp, error) {
	err := l.svcCtx.CommentModel.Delete(in.CommentId)
	if err != nil {
		return &blog.DeleteCommentResp{
			Message: "删除失败: " + err.Error(),
		}, nil
	}

	return &blog.DeleteCommentResp{
		Message: "删除成功",
	}, nil
}
