# RabbitMQ 配置说明

## 配置结构（支持多个 Exchange）

新的配置结构支持一个消费者服务订阅多个 Exchange 的多个队列。

### 配置格式

```yaml
RabbitMQ:
  Username: myuser
  Password: mypass
  Host: 192.168.5.202
  Port: 5672
  VHost: /
  Exchanges:  # 支持多个 Exchange
    - Name: user.exchange      # Exchange 1
      Type: direct
      Durable: true
      AutoDelete: false
      Internal: false
      NoWait: false
      Queues:                  # 该 Exchange 绑定的队列
        - Name: user.login.queue
          BindKey: user.login
        - Name: user.logout.queue
          BindKey: user.logout
    
    - Name: order.exchange     # Exchange 2
      Type: topic
      Durable: true
      AutoDelete: false
      Internal: false
      NoWait: false
      Queues:                  # 该 Exchange 绑定的队列
        - Name: order.notification.queue
          BindKey: order.*
```

---

## 配置示例

### 示例 1：单个 Exchange（推荐）

**配置文件：** `consume.yaml` 或 `consume-with-exchange.yaml.example`

```yaml
RabbitMQ:
  Exchanges:
    - Name: user.exchange
      Type: direct
      Queues:
        - Name: user.login.queue
          BindKey: user.login
        - Name: user.logout.queue
          BindKey: user.logout
```

**生产者代码：**
```go
Send("user.exchange", "user.login", msg)   // → user.login.queue
Send("user.exchange", "user.logout", msg)  // → user.logout.queue
```

---

### 示例 2：多个 Exchange

**配置文件：** `consume-multi-exchange.yaml.example`

```yaml
RabbitMQ:
  Exchanges:
    # 用户 Exchange
    - Name: user.exchange
      Type: direct
      Queues:
        - Name: user.login.queue
          BindKey: user.login
        - Name: user.logout.queue
          BindKey: user.logout
    
    # 订单 Exchange
    - Name: order.exchange
      Type: topic
      Queues:
        - Name: order.notification.queue
          BindKey: order.*  # 订阅所有订单事件
    
    # 日志 Exchange（广播）
    - Name: log.exchange
      Type: fanout
      Queues:
        - Name: log.file.queue
          BindKey: ""  # fanout 不需要 BindKey
```

**生产者代码：**
```go
// 用户服务
Send("user.exchange", "user.login", msg)

// 订单服务
Send("order.exchange", "order.created", msg)
Send("order.exchange", "order.paid", msg)

// 日志服务
Send("log.exchange", "", msg)  // fanout 忽略 routing key
```

---

## 使用场景

### 场景 1：单一业务域
如果你的消费者只处理一个业务域（如用户相关），使用单个 Exchange：

```yaml
Exchanges:
  - Name: user.exchange
    Type: direct
    Queues:
      - Name: user.login.queue
        BindKey: user.login
      - Name: user.register.queue
        BindKey: user.register
```

### 场景 2：多业务域聚合
如果你的消费者需要处理多个业务域（如用户 + 订单），使用多个 Exchange：

```yaml
Exchanges:
  - Name: user.exchange
    Type: direct
    Queues:
      - Name: user.login.queue
        BindKey: user.login
  
  - Name: order.exchange
    Type: topic
    Queues:
      - Name: order.all.queue
        BindKey: order.#  # 订阅所有订单消息
```

### 场景 3：不同路由策略
不同的 Exchange 可以使用不同的路由策略：

```yaml
Exchanges:
  # 精确匹配
  - Name: user.exchange
    Type: direct
    Queues:
      - Name: user.login.queue
        BindKey: user.login
  
  # 模式匹配
  - Name: log.exchange
    Type: topic
    Queues:
      - Name: error.log.queue
        BindKey: "*.error"
      - Name: all.log.queue
        BindKey: "#"
  
  # 广播
  - Name: notification.exchange
    Type: fanout
    Queues:
      - Name: email.queue
      - Name: sms.queue
```

---

## Exchange 类型详解

### 1. Direct（精确匹配）
```yaml
Type: direct
```
- routing key 必须完全匹配 BindKey
- **示例：** `user.login` 只会路由到 BindKey 为 `user.login` 的队列

### 2. Fanout（广播）
```yaml
Type: fanout
```
- 忽略 routing key，发送到所有绑定的队列
- **示例：** 一条消息会发送到所有绑定的队列

### 3. Topic（主题匹配）
```yaml
Type: topic
```
- 支持通配符：
  - `*` 匹配一个单词
  - `#` 匹配零个或多个单词
- **示例：**
  - BindKey: `user.*` 匹配 `user.login`, `user.logout`
  - BindKey: `user.#` 匹配 `user.login.success`, `user.login.fail`

### 4. Headers（头部匹配）
```yaml
Type: headers
```
- 根据消息头部属性路由
- 较少使用

---

## 配置字段说明

### Exchange 配置
- `Name`: Exchange 名称
- `Type`: Exchange 类型（direct/fanout/topic/headers）
- `Durable`: 是否持久化（重启后仍存在）
- `AutoDelete`: 没有队列绑定时是否自动删除
- `Internal`: 是否为内部 Exchange（一般为 false）
- `NoWait`: 是否等待服务器响应

### Queue 配置
- `Name`: 队列名称
- `AutoAck`: 是否自动确认消息
- `AutoDelete`: 没有消费者时是否自动删除
- `Exclusive`: 是否为独占队列
- `NoLocal`: 同一连接的生产者发送的消息是否不接收
- `NoWait`: 是否等待服务器响应
- `BindKey`: 绑定到 Exchange 的 routing key

---

## 架构优势

### 1. 灵活性
- 一个消费者可以订阅多个 Exchange
- 每个 Exchange 可以有不同的路由策略

### 2. 解耦
- 生产者只需要知道 Exchange 名称和 routing key
- 消费者自己决定订阅哪些 Exchange 和队列

### 3. 扩展性
- 新增 Exchange 或队列无需修改生产者
- 新增消费者无需修改现有配置

---

## 推荐配置

- **单一业务域：** 使用单个 Exchange
- **多业务域：** 使用多个 Exchange
- **开发环境：** Type: direct（简单直接）
- **生产环境：** Type: direct 或 topic（根据需求选择）

