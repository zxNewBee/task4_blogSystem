package logic

import (
	"context"
	"time"

	"GoProject/task4_blogSysytem_go-zero_study2/api/user"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserInfoLogic {
	return &UpdateUserInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateUserInfoLogic) UpdateUserInfo(in *user.UpdateUserInfoReq) (*user.UpdateUserInfoResp, error) {
	// 查找用户
	userInfo, err := l.svcCtx.UserModel.FindByID(in.UserId)
	if err != nil {
		return &user.UpdateUserInfoResp{
			Message: "用户不存在",
		}, nil
	}

	// 更新用户信息
	userInfo.Nickname = in.Nickname
	userInfo.Email = in.Email
	userInfo.Avatar = in.Avatar
	userInfo.UpdatedAt = time.Now()

	err = l.svcCtx.UserModel.Update(userInfo)
	if err != nil {
		return &user.UpdateUserInfoResp{
			Message: "更新失败: " + err.Error(),
		}, nil
	}

	return &user.UpdateUserInfoResp{
		Message: "更新成功",
	}, nil
}
