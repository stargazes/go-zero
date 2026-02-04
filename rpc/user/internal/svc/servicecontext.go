package svc

import (
	"agri/lib/rabbitmq"
	"agri/rpc/user/internal/config"

	"github.com/zeromicro/go-zero/core/stores/redis"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

type ServiceContext struct {
	Config   config.Config
	DB       *gorm.DB
	Redis    *redis.Redis
	MqSender rabbitmq.Sender
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{
		Logger: NewGormLogger(),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	
	return &ServiceContext{
		Config: c,
		DB:     db,
		Redis:  redis.MustNewRedis(c.RedisConf),
		MqSender: rabbitmq.MustNewSender(rabbitmq.RabbitSenderConf{
			RabbitConf:  c.RabbitMQ,
			ContentType: "application/json",
		}),
	}
}
