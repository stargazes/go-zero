package rabbitmq

import "fmt"

type RabbitConf struct {
	Username string
	Password string
	Host     string
	Port     int
	VHost    string `json:",optional"`
}

type RabbitListenerConf struct {
	RabbitConf
	Exchanges []ExchangeBindConf `json:",optional"` // 支持多个 Exchange
}

type ExchangeBindConf struct {
	ExchangeConf
	Queues []ConsumerConf // 该 Exchange 绑定的队列
}

type ConsumerConf struct {
	Name       string
	AutoAck    bool   `json:",default=true"`
	AutoDelete bool   `json:",default=false"` // 队列是否自动删除
	Exclusive  bool   `json:",default=false"`
	NoLocal    bool   `json:",default=false"` // 同一连接的生产者发送的消息不会被该消费者接收
	NoWait     bool   `json:",default=false"` // 是否阻塞处理
	BindKey    string `json:",optional"`      // 绑定到 exchange 的 routing key
}

type RabbitSenderConf struct {
	RabbitConf
	ContentType string `json:",default=text/plain"` // MIME content type
	Queues      []QueueConf `json:",optional"` // 需要声明的队列列表
}

type QueueConf struct {
	Name       string
	Durable    bool `json:",default=true"`
	AutoDelete bool `json:",default=false"`
	Exclusive  bool `json:",default=false"`
	NoWait     bool `json:",default=false"`
}

type ExchangeConf struct {
	Name       string // 改为 Name，更清晰
	Type       string `json:",options=direct|fanout|topic|headers"` // exchange type
	Durable    bool   `json:",default=true"`
	AutoDelete bool   `json:",default=false"`
	Internal   bool   `json:",default=false"`
	NoWait     bool   `json:",default=false"`
}

func getRabbitURL(rabbitConf RabbitConf) string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/%s", rabbitConf.Username, rabbitConf.Password,
		rabbitConf.Host, rabbitConf.Port, rabbitConf.VHost)
}
