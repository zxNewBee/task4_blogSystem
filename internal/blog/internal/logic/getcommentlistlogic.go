package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/blog"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/blog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCommentListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCommentListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCommentListLogic {
	return &GetCommentListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetCommentListLogic) GetCommentList(in *blog.GetCommentListReq) (*blog.GetCommentListResp, error) {
	comments, total, err := l.svcCtx.CommentModel.FindByArticleID(in.ArticleId, int64(in.Page), int64(in.PageSize))
	if err != nil {
		return &blog.GetCommentListResp{
			Comments: []*blog.CommentInfo{},
			Total:    0,
		}, nil
	}

	var commentList []*blog.CommentInfo
	for _, comment := range comments {
		commentList = append(commentList, &blog.CommentInfo{
			CommentId: comment.ID,
			ArticleId: comment.ArticleID,
			UserId:    comment.UserID,
			Content:   comment.Content,
			CreatedAt: comment.CreatedAt.Unix(),
		})
	}

	return &blog.GetCommentListResp{
		Comments: commentList,
		Total:    total,
	}, nil
}
