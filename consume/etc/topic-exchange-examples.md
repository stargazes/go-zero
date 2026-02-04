# Topic Exchange 使用示例

Topic Exchange 是最灵活的 Exchange 类型，支持通配符匹配。

## 通配符规则

- `*` (星号)：匹配**一个**单词
- `#` (井号)：匹配**零个或多个**单词
- 单词之间用 `.` (点) 分隔

---

## 示例 1：基础用法（当前配置）

### 配置
```yaml
Exchanges:
  - Name: user.exchange
    Type: topic
    Queues:
      - Name: user.login.queue
        BindKey: user.login      # 精确匹配
      - Name: user.logout.queue
        BindKey: user.logout     # 精确匹配
```

### 生产者发送
```go
Send("user.exchange", "user.login", msg)   // → user.login.queue
Send("user.exchange", "user.logout", msg)  // → user.logout.queue
Send("user.exchange", "user.register", msg) // → 无队列接收（被丢弃）
```

**说明：** Topic 类型也可以精确匹配，和 direct 类型效果一样。

---

## 示例 2：使用 * 通配符（匹配一个单词）

### 配置
```yaml
Exchanges:
  - Name: user.exchange
    Type: topic
    Queues:
      - Name: user.all.queue
        BindKey: user.*          # 匹配 user.xxx
      
      - Name: user.login.queue
        BindKey: user.login      # 精确匹配
```

### 生产者发送
```go
Send("user.exchange", "user.login", msg)    // → user.all.queue + user.login.queue
Send("user.exchange", "user.logout", msg)   // → user.all.queue
Send("user.exchange", "user.register", msg) // → user.all.queue
Send("user.exchange", "user.login.success", msg) // → 无队列接收（两个单词）
```

**说明：** `user.*` 只匹配 `user.` 后面跟**一个**单词的 routing key。

---

## 示例 3：使用 # 通配符（匹配多个单词）

### 配置
```yaml
Exchanges:
  - Name: user.exchange
    Type: topic
    Queues:
      - Name: user.all.queue
        BindKey: user.#          # 匹配 user.xxx.xxx...
      
      - Name: user.login.queue
        BindKey: user.login.#    # 匹配 user.login.xxx...
```

### 生产者发送
```go
Send("user.exchange", "user.login", msg)              // → user.all.queue + user.login.queue
Send("user.exchange", "user.login.success", msg)     // → user.all.queue + user.login.queue
Send("user.exchange", "user.login.fail.retry", msg)  // → user.all.queue + user.login.queue
Send("user.exchange", "user.logout", msg)            // → user.all.queue
Send("user.exchange", "user.register.email", msg)    // → user.all.queue
```

**说明：** `user.#` 匹配所有以 `user.` 开头的 routing key，无论后面有多少个单词。

---

## 示例 4：日志系统（实际应用）

### 配置
```yaml
Exchanges:
  - Name: log.exchange
    Type: topic
    Queues:
      # 所有错误日志
      - Name: error.log.queue
        BindKey: "*.error"       # 匹配 xxx.error
      
      # 用户相关的所有日志
      - Name: user.log.queue
        BindKey: "user.*"        # 匹配 user.xxx
      
      # 用户的错误日志
      - Name: user.error.queue
        BindKey: "user.error"    # 精确匹配
      
      # 所有日志（归档）
      - Name: all.log.queue
        BindKey: "#"             # 匹配所有
```

### 生产者发送
```go
Send("log.exchange", "user.error", msg)
// → error.log.queue (匹配 *.error)
// → user.log.queue (匹配 user.*)
// → user.error.queue (精确匹配)
// → all.log.queue (匹配 #)

Send("log.exchange", "user.info", msg)
// → user.log.queue (匹配 user.*)
// → all.log.queue (匹配 #)

Send("log.exchange", "order.error", msg)
// → error.log.queue (匹配 *.error)
// → all.log.queue (匹配 #)

Send("log.exchange", "system.warning", msg)
// → all.log.queue (匹配 #)
```

---

## 示例 5：订单系统（复杂场景）

### 配置
```yaml
Exchanges:
  - Name: order.exchange
    Type: topic
    Queues:
      # 所有订单事件
      - Name: order.all.queue
        BindKey: order.#
      
      # 订单创建相关
      - Name: order.create.queue
        BindKey: order.create.*
      
      # 订单支付相关
      - Name: order.payment.queue
        BindKey: order.*.payment
      
      # 所有成功事件
      - Name: success.queue
        BindKey: "*.*.success"
```

### 生产者发送
```go
Send("order.exchange", "order.create.success", msg)
// → order.all.queue (匹配 order.#)
// → order.create.queue (匹配 order.create.*)
// → success.queue (匹配 *.*.success)

Send("order.exchange", "order.create.fail", msg)
// → order.all.queue (匹配 order.#)
// → order.create.queue (匹配 order.create.*)

Send("order.exchange", "order.paid.payment", msg)
// → order.all.queue (匹配 order.#)
// → order.payment.queue (匹配 order.*.payment)

Send("order.exchange", "order.shipped", msg)
// → order.all.queue (匹配 order.#)
```

---

## 示例 6：多级分类

### 配置
```yaml
Exchanges:
  - Name: event.exchange
    Type: topic
    Queues:
      # 用户登录相关的所有事件
      - Name: user.login.all.queue
        BindKey: user.login.#
      
      # 用户登录成功
      - Name: user.login.success.queue
        BindKey: user.login.success
      
      # 所有成功事件
      - Name: all.success.queue
        BindKey: "#.success"
      
      # 所有失败事件
      - Name: all.fail.queue
        BindKey: "#.fail"
```

### 生产者发送
```go
Send("event.exchange", "user.login.success", msg)
// → user.login.all.queue (匹配 user.login.#)
// → user.login.success.queue (精确匹配)
// → all.success.queue (匹配 #.success)

Send("event.exchange", "user.login.fail", msg)
// → user.login.all.queue (匹配 user.login.#)
// → all.fail.queue (匹配 #.fail)

Send("event.exchange", "user.login.fail.retry", msg)
// → user.login.all.queue (匹配 user.login.#)

Send("event.exchange", "order.payment.success", msg)
// → all.success.queue (匹配 #.success)
```

---

## Topic vs Direct 对比

### Direct Exchange
```yaml
Type: direct
BindKey: user.login  # 只能精确匹配 "user.login"
```

### Topic Exchange
```yaml
Type: topic
BindKey: user.login  # 可以精确匹配 "user.login"
BindKey: user.*      # 可以匹配 "user.xxx"
BindKey: user.#      # 可以匹配 "user.xxx.xxx..."
BindKey: "*.error"   # 可以匹配 "xxx.error"
BindKey: "#"         # 可以匹配所有
```

**结论：** Topic 类型包含 Direct 的所有功能，还支持通配符。

---

## 推荐的 Routing Key 命名规范

### 格式
```
<业务域>.<操作>.<结果>
```

### 示例
```
user.login.success      # 用户登录成功
user.login.fail         # 用户登录失败
user.register.success   # 用户注册成功
order.create.success    # 订单创建成功
order.payment.success   # 订单支付成功
order.shipped.notify    # 订单发货通知
```

### 优势
- 层次清晰，易于理解
- 方便使用通配符订阅
- 易于扩展和维护

---

## 实际应用建议

### 1. 简单场景
如果只需要精确匹配，Topic 和 Direct 效果一样：
```yaml
Type: topic
BindKey: user.login  # 精确匹配
```

### 2. 需要分类订阅
使用 `*` 通配符：
```yaml
BindKey: user.*      # 订阅所有用户相关事件
BindKey: "*.error"   # 订阅所有错误事件
```

### 3. 需要全量订阅
使用 `#` 通配符：
```yaml
BindKey: user.#      # 订阅所有用户相关事件（包括多级）
BindKey: "#"         # 订阅所有事件
```

### 4. 混合使用
一个队列可以同时接收多种匹配：
```yaml
Queues:
  - Name: important.queue
    BindKey: "*.error"       # 所有错误
  - Name: important.queue
    BindKey: "*.critical"    # 所有严重事件
```

---

## 注意事项

1. **性能**：Topic Exchange 比 Direct Exchange 稍慢（需要模式匹配）
2. **通配符位置**：`*` 和 `#` 只能在单词位置，不能在单词中间
3. **空 routing key**：`#` 可以匹配空 routing key，`*` 不行
4. **大小写**：routing key 区分大小写

---

## 总结

**Topic Exchange 适用于：**
- ✅ 需要灵活路由的场景
- ✅ 需要按分类订阅消息
- ✅ 日志系统、事件系统
- ✅ 需要动态扩展消费者

**推荐使用 Topic 类型**，因为它既可以精确匹配（像 Direct），又支持通配符匹配，非常灵活。
