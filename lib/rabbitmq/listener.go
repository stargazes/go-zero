package rabbitmq

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/queue"
)

type (
	ConsumeHandle func(message string) error

	ConsumeHandler interface {
		Consume(message string) error
	}

	RabbitListener struct {
		conn    *amqp.Connection
		channel *amqp.Channel
		forever chan bool
		handler ConsumeHandler
		queues  RabbitListenerConf
	}
)

func MustNewListener(listenerConf RabbitListenerConf, handler ConsumeHandler) queue.MessageQueue {
	listener := RabbitListener{queues: listenerConf, handler: handler, forever: make(chan bool)}
	conn, err := amqp.Dial(getRabbitURL(listenerConf.RabbitConf))
	if err != nil {
		log.Fatalf("failed to connect rabbitmq, error: %v", err)
	}

	listener.conn = conn
	channel, err := listener.conn.Channel()
	if err != nil {
		log.Fatalf("failed to open a channel: %v", err)
	}

	listener.channel = channel

	// 遍历所有 Exchange 配置
	for _, exchangeBind := range listenerConf.Exchanges {
		// 声明 Exchange
		err := channel.ExchangeDeclare(
			exchangeBind.Name,
			exchangeBind.Type,
			exchangeBind.Durable,
			exchangeBind.AutoDelete,
			exchangeBind.Internal,
			exchangeBind.NoWait,
			nil,
		)
		if err != nil {
			log.Fatalf("failed to declare exchange %s: %v", exchangeBind.Name, err)
		}
		log.Printf("Exchange %s (type: %s) 已声明", exchangeBind.Name, exchangeBind.Type)

		// 声明该 Exchange 绑定的队列
		for _, que := range exchangeBind.Queues {
			_, err := channel.QueueDeclare(
				que.Name,       // 队列名
				true,           // durable 持久化
				que.AutoDelete, // autoDelete
				que.Exclusive,  // exclusive
				que.NoWait,     // noWait
				nil,            // arguments
			)
			if err != nil {
				log.Fatalf("failed to declare queue %s: %v", que.Name, err)
			}
			log.Printf("队列 %s 已声明", que.Name)

			// 将队列绑定到 Exchange
			bindKey := que.BindKey
			if bindKey == "" {
				bindKey = que.Name // 默认使用队列名作为 routing key
			}
			err = channel.QueueBind(
				que.Name,         // 队列名
				bindKey,          // routing key
				exchangeBind.Name, // exchange
				que.NoWait,
				nil,
			)
			if err != nil {
				log.Fatalf("failed to bind queue %s to exchange %s: %v", que.Name, exchangeBind.Name, err)
			}
			log.Printf("队列 %s 已绑定到 Exchange %s (routing key: %s)", que.Name, exchangeBind.Name, bindKey)
		}
	}

	return listener
}

func (q RabbitListener) Start() {
	// 遍历所有 Exchange 的队列
	for _, exchangeBind := range q.queues.Exchanges {
		for _, que := range exchangeBind.Queues {
			msg, err := q.channel.Consume(
				que.Name,
				"",
				que.AutoAck,
				que.Exclusive,
				que.NoLocal,
				que.NoWait,
				nil,
			)
			if err != nil {
				log.Fatalf("failed to consume queue %s, error: %v", que.Name, err)
			}

			go func(queueName string) {
				logx.Infof("开始消费队列: %s", queueName)
				for d := range msg {
					if err := q.handler.Consume(string(d.Body)); err != nil {
						logx.Errorf("Error on consuming: %s, error: %v", string(d.Body), err)
					}
				}
			}(que.Name)
		}
	}

	<-q.forever
}

func (q RabbitListener) Stop() {
	q.channel.Close()
	q.conn.Close()
	close(q.forever)
}
