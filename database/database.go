package database

import (
	datalib "GoProject/blogSystem/dataLib"
	"GoProject/blogSystem/logger"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitDB 初始化数据库连接
func InitDB() (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open("root:123@tcp(127.0.0.1:3306)/blogbackend?charset=utf8mb4&parseTime=True&loc=Local"))
	if err != nil {
		logger.Log.WithError(err).Error("数据库连接失败")
		return nil, err
	}

	// 自动迁移数据库表
	if err := db.AutoMigrate(&datalib.User{}, &datalib.Post{}, &datalib.Comment{}); err != nil {
		logger.Log.WithError(err).Error("数据库自动迁移失败")
		return nil, err
	}

	logger.Log.Println("数据库连接成功并完成迁移")
	return db, nil
}
