package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"GoProject/task4_blogSysytem_go-zero_study2/api/user"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/gateway/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func UserRegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req user.RegisterReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		// 创建用户服务客户端
		userClient := user.NewUserClient(svcCtx.UserRpc.Conn())
		resp, err := userClient.Register(context.Background(), &req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func UserLoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req user.LoginReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		// 创建用户服务客户端
		userClient := user.NewUserClient(svcCtx.UserRpc.Conn())
		resp, err := userClient.Login(context.Background(), &req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func UserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIdStr := r.URL.Query().Get("user_id")
		if userIdStr == "" {
			httpx.Error(w, fmt.Errorf("missing user_id parameter"))
			return
		}

		userId, err := strconv.ParseInt(userIdStr, 10, 64)
		if err != nil {
			httpx.Error(w, fmt.Errorf("invalid user_id parameter"))
			return
		}

		req := &user.GetUserInfoReq{
			UserId: userId,
		}

		// 创建用户服务客户端
		userClient := user.NewUserClient(svcCtx.UserRpc.Conn())
		resp, err := userClient.GetUserInfo(context.Background(), req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}

func UpdateUserInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req user.UpdateUserInfoReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		// 创建用户服务客户端
		userClient := user.NewUserClient(svcCtx.UserRpc.Conn())
		resp, err := userClient.UpdateUserInfo(context.Background(), &req)
		if err != nil {
			logx.Error(err)
			httpx.Error(w, err)
			return
		}

		httpx.OkJson(w, resp)
	}
}
