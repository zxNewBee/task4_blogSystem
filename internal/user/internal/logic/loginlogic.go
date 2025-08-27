package logic

import (
	"context"
	"crypto/md5"
	"fmt"
	"time"

	"GoProject/task4_blogSysytem_go-zero_study2/api/user"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/svc"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	// 查找用户
	userInfo, err := l.svcCtx.UserModel.FindByUsername(in.Username)
	if err != nil {
		return &user.LoginResp{
			UserId:  0,
			Token:   "",
			Message: "用户不存在",
		}, nil
	}

	// 验证密码
	if userInfo.Password != l.hashPassword(in.Password) {
		return &user.LoginResp{
			UserId:  0,
			Token:   "",
			Message: "密码错误",
		}, nil
	}

	// 生成JWT token
	token, err := l.generateToken(userInfo.ID)
	if err != nil {
		return &user.LoginResp{
			UserId:  0,
			Token:   "",
			Message: "生成token失败",
		}, nil
	}

	return &user.LoginResp{
		UserId:  userInfo.ID,
		Token:   token,
		Message: "登录成功",
	}, nil
}

func (l *LoginLogic) hashPassword(password string) string {
	hash := md5.Sum([]byte(password + l.svcCtx.Config.Salt))
	return fmt.Sprintf("%x", hash)
}

func (l *LoginLogic) generateToken(userID int64) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(l.svcCtx.Config.JwtSecret))
}
