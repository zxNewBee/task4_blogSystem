package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"GoProject/blogSystem/database"
	"GoProject/blogSystem/logger"
	"GoProject/blogSystem/routes"
)

func main() {
	// 初始化日志
	logger.Init()

	// 初始化数据库
	db, err := database.InitDB()
	if err != nil {
		logger.Log.Fatalf("数据库初始化失败: %v", err)
	}

	// 设置路由
	r := routes.SetupRoutes(db)

	srv := &http.Server{Addr: ":8081", Handler: r}

	// 启动服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("服务启动失败: %v\n", err)
		}
	}()
	logger.Log.Println("服务已启动 :8081")

	// // 启动服务器
	// log.Println("Server starting on :8081")
	// if err := r.Run(":8081"); err != nil {
	// 	log.Fatal("Failed to start server:", err)
	// }

	logger.Log.Println("服务已启动 :8081")

	// 监听系统信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Println("正在关闭服务...")

	// 给 5 秒时间处理完请求
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatalf("服务强制关闭: %v\n", err)
	}

	logger.Log.Println("服务已退出")
}
