package controllers

import (
	"net/http"
	"strconv"

	"GoProject/blogSystem/app"
	"GoProject/blogSystem/services"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	postService *services.PostService
}

func NewPostController(postService *services.PostService) *PostController {
	return &PostController{postService: postService}
}

func (c *PostController) Create(ctx *gin.Context) {
	userIDValue, _ := ctx.Get("user_id")
	userID := userIDValue.(int)

	var req services.CreatePostRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(app.NewBadRequest("请求参数错误: " + err.Error()))
		return
	}
	post, err := c.postService.CreatePost(userID, req)
	if err != nil {
		ctx.Error(app.FromError(err))
		return
	}
	ctx.JSON(http.StatusCreated, post)
}

func (c *PostController) List(ctx *gin.Context) {
	posts, err := c.postService.GetAllPosts()
	if err != nil {
		ctx.Error(app.FromError(err))
		return
	}
	ctx.JSON(http.StatusOK, posts)
}

func (c *PostController) Detail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.Error(app.NewBadRequest("无效的ID"))
		return
	}
	post, err := c.postService.GetPostByID(id)
	if err != nil {
		ctx.Error(app.FromError(err))
		return
	}
	ctx.JSON(http.StatusOK, post)
}

func (c *PostController) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.Error(app.NewBadRequest("无效的ID"))
		return
	}
	userIDValue, _ := ctx.Get("user_id")
	userID := userIDValue.(int)

	var req services.UpdatePostRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.Error(app.NewBadRequest("请求参数错误: " + err.Error()))
		return
	}
	post, err := c.postService.UpdatePost(id, userID, req)
	if err != nil {
		if err.Error() == "无权限操作" {
			ctx.Error(app.NewForbidden("无权限操作"))
		} else {
			ctx.Error(app.FromError(err))
		}
		return
	}
	ctx.JSON(http.StatusOK, post)
}

func (c *PostController) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.Error(app.NewBadRequest("无效的ID"))
		return
	}
	userIDValue, _ := ctx.Get("user_id")
	userID := userIDValue.(int)

	if err := c.postService.DeletePost(id, userID); err != nil {
		if err.Error() == "无权限操作" {
			ctx.Error(app.NewForbidden("无权限操作"))
		} else {
			ctx.Error(app.FromError(err))
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
