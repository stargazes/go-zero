# RabbitMQ 使用说明

## 两种消息发送模式

### 模式 1：直接发送到队列（简单模式）

适用于简单的点对点消息场景。

#### 生产者配置（RPC 服务）
```yaml
# rpc/user/etc/user.yaml
RabbitMQ:
  Username: guest
  Password: guest
  Host: localhost
  Port: 5672
  VHost: /
  ContentType: text/plain
```

#### 生产者代码
```go
// 直接发送到队列，exchange 为空字符串
err := l.svcCtx.MqPusher.Send("", "user.login.queue", msg)
```

#### 消费者配置
```yaml
# consume/etc/consume.yaml
RabbitMQ:
  Username: guest
  Password: guest
  Host: localhost
  Port: 5672
  VHost: /
  ListenerQueues:
    - Name: user.login.queue
      AutoAck: false
      AutoDelete: false
      Exclusive: false
      NoLocal: false
      NoWait: false
```

---

### 模式 2：通过 Exchange 发送（推荐生产环境）

支持更灵活的路由策略，适用于复杂场景。

#### 生产者配置（RPC 服务）
```yaml
# rpc/user/etc/user.yaml
RabbitMQ:
  Username: guest
  Password: guest
  Host: localhost
  Port: 5672
  VHost: /
  ContentType: text/plain
```

#### 生产者代码
```go
// 通过 exchange 发送，routing key 可以是任意字符串
err := l.svcCtx.MqPusher.Send("user.exchange", "user.login", msg)
err := l.svcCtx.MqPusher.Send("user.exchange", "user.logout", msg)
```

#### 消费者配置
```yaml
# consume/etc/consume.yaml
RabbitMQ:
  Username: guest
  Password: guest
  Host: localhost
  Port: 5672
  VHost: /
  Exchange:
    ExchangeName: user.exchange
    Type: direct  # direct/fanout/topic/headers
    Durable: true
    AutoDelete: false
    Internal: false
    NoWait: false
  ListenerQueues:
    - Name: user.login.queue
      AutoAck: false
      AutoDelete: false
      Exclusive: false
      NoLocal: false
      NoWait: false
      BindKey: user.login  # routing key，用于绑定到 exchange
    - Name: user.logout.queue
      AutoAck: false
      AutoDelete: false
      Exclusive: false
      NoLocal: false
      NoWait: false
      BindKey: user.logout
```

---

## Exchange 类型说明

### 1. Direct Exchange（精确匹配）
- routing key 必须完全匹配
- 适用于点对点消息
```yaml
Type: direct
```

### 2. Fanout Exchange（广播）
- 忽略 routing key，发送到所有绑定的队列
- 适用于广播消息
```yaml
Type: fanout
```

### 3. Topic Exchange（主题匹配）
- 支持通配符：`*` 匹配一个单词，`#` 匹配多个单词
- 适用于复杂的路由规则
```yaml
Type: topic
# 示例：
# user.* 匹配 user.login, user.logout
# user.# 匹配 user.login.success, user.login.fail
```

### 4. Headers Exchange（头部匹配）
- 根据消息头部属性路由
- 较少使用
```yaml
Type: headers
```

---

## 架构说明

### 职责分离
- **生产者（RPC 服务）**：只负责发送消息，不声明队列和 Exchange
- **消费者（Consume 服务）**：负责声明 Exchange、队列，并绑定关系

### 优势
1. 多个 RPC 服务可以共享相同的 RabbitMQ 配置
2. 队列管理集中在消费者，职责清晰
3. 生产者和消费者解耦，易于扩展

---

## 选择建议

- **简单场景**：使用模式 1（直接发送到队列）
- **生产环境**：推荐使用模式 2（通过 Exchange）
  - 更灵活的路由策略
  - 易于添加新的消费者
  - 支持消息广播和复杂路由
