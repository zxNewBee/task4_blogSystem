package logic

import (
	"context"
	"crypto/md5"
	"fmt"
	"time"

	"GoProject/task4_blogSysytem_go-zero_study2/api/user"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/model"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegisterReq) (*user.RegisterResp, error) {
	// 检查用户名是否已存在
	existingUser, err := l.svcCtx.UserModel.FindByUsername(in.Username)
	if err == nil && existingUser != nil {
		return &user.RegisterResp{
			UserId:  0,
			Message: "用户名已存在",
		}, nil
	}

	// 检查邮箱是否已存在
	existingEmail, err := l.svcCtx.UserModel.FindByEmail(in.Email)
	if err == nil && existingEmail != nil {
		return &user.RegisterResp{
			UserId:  0,
			Message: "邮箱已存在",
		}, nil
	}

	// 创建新用户
	now := time.Now()
	newUser := &model.User{
		Username:  in.Username,
		Password:  l.hashPassword(in.Password),
		Email:     in.Email,
		Nickname:  in.Nickname,
		CreatedAt: now,
		UpdatedAt: now,
	}

	err = l.svcCtx.UserModel.Create(newUser)
	if err != nil {
		return &user.RegisterResp{
			UserId:  0,
			Message: "注册失败: " + err.Error(),
		}, nil
	}

	return &user.RegisterResp{
		UserId:  newUser.ID,
		Message: "注册成功",
	}, nil
}

func (l *RegisterLogic) hashPassword(password string) string {
	// 简单的密码哈希，实际项目中应使用更安全的方法
	hash := md5.Sum([]byte(password + l.svcCtx.Config.Salt))
	return fmt.Sprintf("%x", hash)
}
