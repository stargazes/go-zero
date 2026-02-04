# RabbitMQ 架构设计文档

## 设计原则

### 职责分离
- **生产者（Producer）**：只负责发送消息，不声明队列和 Exchange
- **消费者（Consumer）**：负责声明 Exchange、队列，并建立绑定关系

### 优势
1. 多个生产者可以共享相同的配置
2. 队列管理集中在消费者，职责清晰
3. 生产者和消费者解耦，易于扩展
4. 新增消费者无需修改生产者代码

---

## 核心组件

### 1. Sender（生产者）

**职责：** 发送消息到 Exchange 或队列

**配置：**
```go
type RabbitSenderConf struct {
    RabbitConf
    ContentType string  // MIME 类型，如 "text/plain", "application/json"
}
```

**使用：**
```go
sender := rabbitmq.MustNewSender(rabbitmq.RabbitSenderConf{
    RabbitConf:  c.RabbitMQ,
    ContentType: "text/plain",
})

// 发送到 Exchange
sender.Send("user.exchange", "user.login", msg)

// 直接发送到队列（使用默认 Exchange）
sender.Send("", "user.login.queue", msg)
```

---

### 2. Listener（消费者）

**职责：** 声明 Exchange、队列，建立绑定，消费消息

**配置：**
```go
type RabbitListenerConf struct {
    RabbitConf
    Exchanges []ExchangeBindConf  // 支持多个 Exchange
}

type ExchangeBindConf struct {
    ExchangeConf
    Queues []ConsumerConf  // 该 Exchange 绑定的队列
}

type ExchangeConf struct {
    Name       string  // Exchange 名称
    Type       string  // direct/fanout/topic/headers
    Durable    bool    // 持久化
    AutoDelete bool    // 自动删除
    Internal   bool    // 内部 Exchange
    NoWait     bool    // 是否等待
}

type ConsumerConf struct {
    Name       string  // 队列名称
    AutoAck    bool    // 自动确认
    AutoDelete bool    // 自动删除
    Exclusive  bool    // 独占队列
    NoLocal    bool    // 不接收同连接的消息
    NoWait     bool    // 是否等待
    BindKey    string  // 绑定的 routing key
}
```

**使用：**
```go
listener := rabbitmq.MustNewListener(listenerConf, handler)
listener.Start()
```

---

### 3. Admin（管理工具）

**职责：** 手动声明 Exchange、队列，建立绑定

**使用：**
```go
admin := rabbitmq.MustNewAdmin(rabbitConf)

// 声明 Exchange
admin.DeclareExchange(exchangeConf, nil)

// 声明队列
admin.DeclareQueue(queueConf, nil)

// 绑定队列到 Exchange
admin.Bind("queue.name", "routing.key", "exchange.name", false, nil)
```

---

## 配置结构

### 单个 Exchange（最常见）

```yaml
RabbitMQ:
  Username: myuser
  Password: mypass
  Host: 192.168.5.202
  Port: 5672
  VHost: /
  Exchanges:
    - Name: user.exchange
      Type: topic
      Durable: true
      AutoDelete: false
      Internal: false
      NoWait: false
      Queues:
        - Name: user.login.queue
          AutoAck: false
          AutoDelete: false
          Exclusive: false
          NoLocal: false
          NoWait: false
          BindKey: user.login
        - Name: user.logout.queue
          AutoAck: false
          AutoDelete: false
          Exclusive: false
          NoLocal: false
          NoWait: false
          BindKey: user.logout
```

### 多个 Exchange（复杂场景）

```yaml
RabbitMQ:
  Exchanges:
    # 用户 Exchange
    - Name: user.exchange
      Type: direct
      Queues:
        - Name: user.login.queue
          BindKey: user.login
    
    # 订单 Exchange
    - Name: order.exchange
      Type: topic
      Queues:
        - Name: order.all.queue
          BindKey: order.#
    
    # 日志 Exchange
    - Name: log.exchange
      Type: fanout
      Queues:
        - Name: log.file.queue
```

---

## Exchange 类型

### 1. Direct（精确匹配）
- routing key 必须完全匹配 BindKey
- 适用于点对点消息

### 2. Fanout（广播）
- 忽略 routing key，发送到所有绑定的队列
- 适用于广播消息

### 3. Topic（主题匹配）
- 支持通配符：`*` 匹配一个单词，`#` 匹配多个单词
- 最灵活，推荐使用

### 4. Headers（头部匹配）
- 根据消息头部属性路由
- 较少使用

---

## 消息流程

### 使用 Exchange 模式

```
生产者 → Exchange → 根据 routing key 匹配 BindKey → Queue → 消费者
```

**示例：**
```
1. 生产者发送：Send("user.exchange", "user.login", msg)
2. Exchange 查找：哪些队列的 BindKey 匹配 "user.login"
3. 找到匹配：user.login.queue (BindKey: user.login)
4. 路由消息：msg → user.login.queue
5. 消费者消费：LoginHandler.Consume(msg)
```

### 直接队列模式

```
生产者 → 默认 Exchange → Queue → 消费者
```

**示例：**
```
1. 生产者发送：Send("", "user.login.queue", msg)
2. 使用默认 Exchange，routing key 就是队列名
3. 直接路由：msg → user.login.queue
4. 消费者消费：LoginHandler.Consume(msg)
```

---

## 最佳实践

### 1. Routing Key 命名规范

**格式：** `<业务域>.<操作>.<结果>`

**示例：**
```
user.login.success
user.login.fail
user.register.success
order.create.success
order.payment.success
```

### 2. Exchange 命名规范

**格式：** `<业务域>.exchange`

**示例：**
```
user.exchange
order.exchange
log.exchange
notification.exchange
```

### 3. Queue 命名规范

**格式：** `<业务域>.<功能>.queue`

**示例：**
```
user.login.queue
user.logout.queue
order.notification.queue
log.error.queue
```

### 4. 推荐配置

- **Exchange 类型：** 推荐使用 `topic`（最灵活）
- **Durable：** 设置为 `true`（持久化）
- **AutoDelete：** 设置为 `false`（不自动删除）
- **AutoAck：** 设置为 `false`（手动确认，更可靠）

---

## 扩展场景

### 场景 1：新增消费者

**无需修改生产者代码，只需在消费者配置中添加：**

```yaml
Queues:
  - Name: user.audit.queue  # 新增审计队列
    BindKey: user.#         # 订阅所有用户事件
```

### 场景 2：新增业务域

**添加新的 Exchange：**

```yaml
Exchanges:
  - Name: payment.exchange  # 新增支付 Exchange
    Type: topic
    Queues:
      - Name: payment.notify.queue
        BindKey: payment.*
```

### 场景 3：消息广播

**使用 Fanout 类型：**

```yaml
Exchanges:
  - Name: notification.exchange
    Type: fanout
    Queues:
      - Name: email.queue
      - Name: sms.queue
      - Name: push.queue
```

**生产者发送一次，三个队列都会收到：**
```go
Send("notification.exchange", "", msg)
```

---

## 总结

### 核心设计
- **生产者**：只管发送，不管队列
- **消费者**：负责声明和绑定
- **Exchange**：路由中心，解耦生产者和消费者

### 推荐配置
- **Exchange 类型**：topic（最灵活）
- **持久化**：Durable = true
- **手动确认**：AutoAck = false

### 扩展性
- 新增消费者无需修改生产者
- 支持多个 Exchange 和复杂路由
- 配置清晰，易于维护
