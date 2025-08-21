package middleware

import (
	"GoProject/blogSystem/app"
	"GoProject/blogSystem/logger"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		lastErr := c.Errors.Last().Err
		var appErr *app.AppError
		switch e := lastErr.(type) {
		case *app.AppError:
			appErr = e
		default:
			appErr = app.FromError(e)
		}

		status := appErr.StatusCode
		message := appErr.Message

		logger.Log.WithFields(map[string]interface{}{
			"method":  c.Request.Method,
			"path":    c.Request.URL.Path,
			"status":  status,
			"message": message,
		}).Error("request error")

		if !c.Writer.Written() {
			c.JSON(status, gin.H{"error": message})
		}
	}
}
