package svc

import (
	"GoProject/task4_blogSysytem_go-zero_study2/internal/gateway/internal/config"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config  config.Config
	UserRpc zrpc.Client
	BlogRpc zrpc.Client
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:  c,
		UserRpc: zrpc.MustNewClient(c.UserRpc),
		BlogRpc: zrpc.MustNewClient(c.BlogRpc),
	}
}
