package config

import (
	"agri/lib/rabbitmq"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	RabbitMQ  rabbitmq.RabbitListenerConf
	UserRpc   zrpc.RpcClientConf
	DB        struct {
		DataSource string
	}
	RedisConf redis.RedisConf
}
