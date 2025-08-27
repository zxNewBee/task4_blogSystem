package svc

import (
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/config"
	"GoProject/task4_blogSysytem_go-zero_study2/internal/user/internal/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config   config.Config
	UserModel model.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.MySQL.DataSource)
	
	return &ServiceContext{
		Config:   c,
		UserModel: model.NewUserModel(conn),
	}
}
