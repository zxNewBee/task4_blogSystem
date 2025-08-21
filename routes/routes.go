package routes

import (
	"GoProject/blogSystem/controllers"
	"GoProject/blogSystem/middleware"
	"GoProject/blogSystem/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes 设置路由
func SetupRoutes(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.ErrorHandler())

	// 创建服务和控制器
	userService := services.NewUserService(db)
	userController := controllers.NewUserController(userService)
	postService := services.NewPostService(db)
	postController := controllers.NewPostController(postService)

	// 公开路由
	public := r.Group("/api")
	{
		// 用户注册
		public.POST("/register", userController.Register)
		// 用户登录
		public.POST("/login", userController.Login)

		// 文章公开读取
		public.GET("/posts", postController.List)
		public.GET("/posts/:id", postController.Detail)
	}

	// 需要认证的路由
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// 获取用户信息
		protected.GET("/profile", userController.GetProfile)

		// 文章的增删改（需登录）
		protected.POST("/posts", postController.Create)
		protected.PUT("/posts/:id", postController.Update)
		protected.DELETE("/posts/:id", postController.Delete)
	}

	return r
}
