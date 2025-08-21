package middleware

import (
	"strings"

	"GoProject/blogSystem/app"
	"GoProject/blogSystem/auth"
	"GoProject/blogSystem/logger"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从请求头获取Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Error(app.NewUnauthorized("缺少认证token"))
			c.Abort()
			return
		}

		// 检查Bearer前缀
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.Error(app.NewUnauthorized("无效的token格式"))
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		// 验证token
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			logger.Log.WithError(err).Warn("token 验证失败")
			c.Error(app.NewUnauthorized("无效的token"))
			c.Abort()
			return
		}

		// 将用户信息存储到上下文中
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
