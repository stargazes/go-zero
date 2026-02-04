package main

import (
	"flag"

	"agri/consume/internal/config"
	"agri/consume/internal/handler"
	"agri/consume/internal/svc"
	"agri/lib/rabbitmq"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/queue"
)

var configFile = flag.String("f", "etc/consume.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 初始化服务上下文
	svcCtx := svc.NewServiceContext(c)

	// 为每个队列创建对应的 handler 和 listener
	listeners := make([]queue.MessageQueue, 0)

	// 遍历所有 Exchange 和队列
	for _, exchangeBind := range c.RabbitMQ.Exchanges {
		for _, queueConf := range exchangeBind.Queues {
			var consumer rabbitmq.ConsumeHandler

			// 根据队列名称分配不同的 handler
			switch queueConf.Name {
			case "user.login.queue":
				consumer = handler.NewLoginHandler(svcCtx)
				logx.Infof("注册 LoginHandler 到队列: %s (Exchange: %s)", queueConf.Name, exchangeBind.Name)

			case "user.logout.queue":
				consumer = handler.NewLogoutHandler(svcCtx)
				logx.Infof("注册 LogoutHandler 到队列: %s (Exchange: %s)", queueConf.Name, exchangeBind.Name)

			default:
				logx.Errorf("未知的队列: %s", queueConf.Name)
				continue
			}

			// 为每个队列创建独立的 listener
			listenerConf := rabbitmq.RabbitListenerConf{
				RabbitConf: c.RabbitMQ.RabbitConf,
				Exchanges: []rabbitmq.ExchangeBindConf{
					{
						ExchangeConf: exchangeBind.ExchangeConf,
						Queues:       []rabbitmq.ConsumerConf{queueConf},
					},
				},
			}
			listener := rabbitmq.MustNewListener(listenerConf, consumer)
			listeners = append(listeners, listener)
		}
	}

	logx.Infof("Starting user consume service with %d listeners...", len(listeners))

	// 启动所有 listener（每个在独立的 goroutine 中）
	for i, listener := range listeners {
		go func(idx int, l queue.MessageQueue) {
			logx.Infof("启动 listener #%d", idx+1)
			l.Start()
		}(i, listener)
	}

	// 阻塞主线程
	select {}
}
