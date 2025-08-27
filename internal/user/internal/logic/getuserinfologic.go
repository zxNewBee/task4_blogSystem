package logic

import (
	"context"

	"GoProject/task4_blogSysytem_go-zero_study2/api/user"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserInfoLogic {
	return &GetUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserInfoLogic) GetUserInfo(in *user.GetUserInfoReq) (*user.GetUserInfoResp, error) {
	// 查找用户
	userInfo, err := l.svcCtx.UserModel.FindByID(in.UserId)
	if err != nil {
		return &user.GetUserInfoResp{
			UserId: 0,
		}, nil
	}

	return &user.GetUserInfoResp{
		UserId:    userInfo.ID,
		Username:  userInfo.Username,
		Email:     userInfo.Email,
		Nickname:  userInfo.Nickname,
		Avatar:    userInfo.Avatar,
		CreatedAt: userInfo.CreatedAt.Unix(),
		UpdatedAt: userInfo.UpdatedAt.Unix(),
	}, nil
}
