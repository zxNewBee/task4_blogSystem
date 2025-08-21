package controllers

import (
	"net/http"

	"GoProject/blogSystem/app"
	"GoProject/blogSystem/services"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *services.UserService
}

func NewUserController(userService *services.UserService) *UserController {
	return &UserController{userService: userService}
}

// Register 用户注册
func (c *UserController) Register(ctx *gin.Context) {
	var req services.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(app.NewBadRequest("请求参数错误: " + err.Error()))
		return
	}

	if err := c.userService.Register(req); err != nil {
		ctx.Error(app.NewBadRequest(err.Error()))
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"message": "注册成功"})
}

// Login 用户登录
func (c *UserController) Login(ctx *gin.Context) {
	var req services.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(app.NewBadRequest("请求参数错误: " + err.Error()))
		return
	}

	token, err := c.userService.Login(req)
	if err != nil {
		ctx.Error(app.NewUnauthorized(err.Error()))
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   token,
	})
}

// GetProfile 获取用户信息
func (c *UserController) GetProfile(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.Error(app.NewUnauthorized("未找到用户信息"))
		return
	}

	user, err := c.userService.GetUserByID(userID.(int))
	if err != nil {
		ctx.Error(app.NewNotFound("用户不存在"))
		return
	}

	// 不返回密码信息
	ctx.JSON(http.StatusOK, gin.H{
		"id":       user.ID,
		"username": user.UserName,
		"email":    user.Email,
	})
}
