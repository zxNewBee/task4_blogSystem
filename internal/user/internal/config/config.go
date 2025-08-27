package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf // 继承go-zero的RPC服务器配置
	MySQL              struct {
		DataSource string
	}
	RedisConf redis.RedisConf
	Salt      string
	JwtSecret string
}
