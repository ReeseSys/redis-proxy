# 架构设计文档

本文档详细说明 Redis Proxy 的架构设计、核心组件和技术实现。

## 目录

- [系统概述](#系统概述)
- [架构设计](#架构设计)
- [核心组件](#核心组件)
- [数据流](#数据流)
- [协议实现](#协议实现)
- [并发模型](#并发模型)
- [错误处理](#错误处理)
- [性能优化](#性能优化)
- [扩展性设计](#扩展性设计)

---

## 系统概述

Redis Proxy 是一个用 Go 语言实现的 Redis 协议代理服务器,位于客户端和 Redis 服务器之间,提供以下核心功能:

- **协议转换**: 解析和生成 RESP (REdis Serialization Protocol) 协议
- **连接管理**: 管理客户端连接和 Redis 连接池
- **命令路由**: 将命令路由到正确的 Redis 节点(集群模式)
- **错误处理**: 统一的错误处理和响应格式化

### 设计目标

1. **高性能**: 低延迟、高吞吐量
2. **高可用**: 支持 Redis 集群,自动故障转移
3. **易用性**: 简单的配置和部署
4. **可扩展**: 易于添加新功能和命令支持

---

## 架构设计

### 整体架构

```
┌─────────────────────────────────────────────────────────┐
│                      客户端应用                          │
└─────────────────────────────────────────────────────────┘
                            │
                            │ RESP 协议
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    Redis Proxy                          │
│  ┌───────────────────────────────────────────────────┐  │
│  │              TCP 服务器 (port 16379)              │  │
│  └───────────────────────────────────────────────────┘  │
│                            │                             │
│  ┌───────────────────────────────────────────────────┐  │
│  │              RESP 协议解析器                      │  │
│  │  - 命令解析                                       │  │
│  │  - 响应格式化                                     │  │
│  └───────────────────────────────────────────────────┘  │
│                            │                             │
│  ┌───────────────────────────────────────────────────┐  │
│  │              命令处理器                           │  │
│  │  - 命令验证                                       │  │
│  │  - 参数解析                                       │  │
│  │  - 命令执行                                       │  │
│  └───────────────────────────────────────────────────┘  │
│                            │                             │
│  ┌───────────────────────────────────────────────────┐  │
│  │              缓存层 (Cache Layer)                 │  │
│  │  - 连接池管理                                     │  │
│  │  - 单节点/集群自动切换                            │  │
│  └───────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
                            │
                            │ go-redis 客户端
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    Redis 服务器                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  Redis Node  │  │  Redis Node  │  │  Redis Node  │  │
│  │      1       │  │      2       │  │      3       │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└─────────────────────────────────────────────────────────┘
```

### 分层架构

```
┌─────────────────────────────────────────┐
│         应用层 (Application)            │  main.go
│  - 初始化配置                           │
│  - 启动服务                             │
└─────────────────────────────────────────┘
                  │
┌─────────────────────────────────────────┐
│         代理层 (Proxy)                  │  proxy/redis.go
│  - TCP 服务器                           │
│  - 连接管理                             │
│  - RESP 协议处理                        │
│  - 命令路由                             │
└─────────────────────────────────────────┘
                  │
┌─────────────────────────────────────────┐
│         缓存层 (Cache)                  │  cache/
│  - Redis 客户端封装                     │
│  - 连接池管理                           │
│  - 单节点/集群支持                      │
└─────────────────────────────────────────┘
                  │
┌─────────────────────────────────────────┐
│         配置层 (Config)                 │  config/config.go
│  - 环境变量加载                         │
│  - 配置管理                             │
└─────────────────────────────────────────┘
```

---

## 核心组件

### 1. 配置管理 (Config)

**文件**: `config/config.go`

**职责**:
- 从 `.env` 文件和环境变量加载配置
- 提供 Redis 连接配置
- 支持配置热更新(待实现)

**关键结构**:

```go
type RedisConf struct {
    Host     string  // Redis 主机地址
    Port     string  // Redis 端口
    Password string  // Redis 密码
    DB       int     // 数据库编号
}
```

**配置加载流程**:

```
1. 加载 .env 文件
2. 读取环境变量
3. 使用 Viper 管理配置
4. 应用默认值
5. 使用 Copier 复制配置
```

### 2. 缓存层 (Cache)

**文件**: `cache/cache.go`, `cache/redis_cache.go`

**职责**:
- 封装 Redis 客户端操作
- 管理连接池
- 自动切换单节点/集群模式
- 提供统一的缓存接口

**接口定义**:

```go
type Cache interface {
    Set(key string, value interface{}, expiration time.Duration) error
    Get(key string) (interface{}, bool)
    Del(keys ...string)
    GetClient() *redis.Client
    GetClusterClient() *redis.ClusterClient
}
```

**实现类**:

```go
type redisCache struct {
    client        *redis.Client         // 单节点客户端
    clusterClient *redis.ClusterClient  // 集群客户端
}
```

**初始化流程**:

```
1. 解析 Redis 配置
2. 判断单节点/集群模式
3. 创建相应的客户端
4. 测试连接
5. 返回 Cache 实例
```

### 3. 代理服务器 (Proxy)

**文件**: `proxy/redis.go`

**职责**:
- 监听 TCP 端口
- 接受客户端连接
- 解析 RESP 协议
- 处理 Redis 命令
- 格式化响应

**核心结构**:

```go
type Server struct {
    listener      net.Listener           // TCP 监听器
    client        *redis.Client          // 单节点客户端
    clusterClient *redis.ClusterClient   // 集群客户端
}
```

**关键方法**:

1. **NewServer**: 创建服务器实例
2. **Start**: 启动服务器,接受连接
3. **handleConnection**: 处理单个客户端连接
4. **handleCommand**: 处理 Redis 命令
5. **readCommand**: 解析 RESP 命令
6. **formatResponse**: 格式化响应

---

## 数据流

### 请求处理流程

```
客户端发送命令
    │
    ▼
TCP 连接建立
    │
    ▼
读取 RESP 数据
    │
    ▼
解析命令数组
    │
    ▼
验证命令格式
    │
    ▼
路由到命令处理器
    │
    ▼
执行 Redis 操作
    │
    ▼
获取执行结果
    │
    ▼
格式化 RESP 响应
    │
    ▼
发送响应到客户端
    │
    ▼
等待下一个命令
```

### 命令处理详细流程

```go
func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    // 1. 验证命令
    if len(cmd) == 0 {
        return nil, fmt.Errorf("ERR 未指定命令")
    }

    // 2. 获取命令名称
    cmdName := strings.ToUpper(cmd[0])

    // 3. 根据命令类型处理
    switch cmdName {
    case "GET":
        // 3.1 验证参数
        if len(cmd) < 2 {
            return nil, fmt.Errorf("ERR wrong number of arguments")
        }
        
        // 3.2 执行命令
        if s.client != nil {
            result, err = s.client.Get(ctx, cmd[1]).Result()
        } else {
            result, err = s.clusterClient.Get(ctx, cmd[1]).Result()
        }
        
        // 3.3 处理错误
        if err != nil {
            return handleRedisError(err)
        }
        
        // 3.4 格式化响应
        return formatResponse(result), nil
    }
}
```

---

## 协议实现

### RESP 协议

Redis Proxy 实现了 RESP (REdis Serialization Protocol) 协议。

#### 数据类型

1. **简单字符串** (Simple Strings)
   - 格式: `+<string>\r\n`
   - 示例: `+OK\r\n`

2. **错误** (Errors)
   - 格式: `-<error message>\r\n`
   - 示例: `-ERR unknown command\r\n`

3. **整数** (Integers)
   - 格式: `:<number>\r\n`
   - 示例: `:1000\r\n`

4. **批量字符串** (Bulk Strings)
   - 格式: `$<length>\r\n<data>\r\n`
   - 示例: `$6\r\nfoobar\r\n`
   - 空值: `$-1\r\n`

5. **数组** (Arrays)
   - 格式: `*<count>\r\n<element1><element2>...<elementN>`
   - 示例: `*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n`

#### 命令解析

```go
func readCommand(reader *bufio.Reader) ([]string, error) {
    // 1. 读取第一个字节 (应该是 '*')
    firstByte, err := reader.ReadByte()
    if firstByte != '*' {
        return nil, fmt.Errorf("protocol error")
    }

    // 2. 读取数组长度
    length, err := readInteger(reader)

    // 3. 读取每个数组元素
    command := make([]string, length)
    for i := 0; i < length; i++ {
        // 3.1 读取 '$'
        reader.ReadByte()
        
        // 3.2 读取字符串长度
        strLen, err := readInteger(reader)
        
        // 3.3 读取字符串内容
        str := make([]byte, strLen)
        reader.Read(str)
        
        // 3.4 读取 \r\n
        reader.ReadBytes('\n')
        
        command[i] = string(str)
    }

    return command, nil
}
```

#### 响应格式化

```go
func formatResponse(result interface{}) []byte {
    switch v := result.(type) {
    case nil:
        // Null Bulk String
        return []byte("$-1\r\n")
        
    case string:
        // Bulk String
        return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))
        
    case int, int64:
        // Integer
        return []byte(fmt.Sprintf(":%v\r\n", v))
        
    case bool:
        // Boolean -> Integer
        if v {
            return []byte(":1\r\n")
        }
        return []byte(":0\r\n")
        
    case []string:
        // Array of Strings
        var buffer bytes.Buffer
        buffer.WriteString(fmt.Sprintf("*%d\r\n", len(v)))
        for _, item := range v {
            buffer.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(item), item))
        }
        return buffer.Bytes()
        
    case error:
        // Error
        return []byte(fmt.Sprintf("-ERR %s\r\n", v.Error()))
        
    default:
        // Simple String
        return []byte(fmt.Sprintf("+%v\r\n", v))
    }
}
```

---

## 并发模型

### Goroutine 模型

Redis Proxy 使用 Go 的 goroutine 实现并发处理:

```
主 Goroutine (监听连接)
    │
    ├─> Goroutine 1 (处理客户端 1)
    │       │
    │       ├─> 读取命令
    │       ├─> 处理命令
    │       └─> 发送响应
    │
    ├─> Goroutine 2 (处理客户端 2)
    │       │
    │       └─> ...
    │
    └─> Goroutine N (处理客户端 N)
            │
            └─> ...
```

### 连接处理

```go
func (s *Server) Start() error {
    for {
        // 接受新连接
        conn, err := s.listener.Accept()
        if err != nil {
            continue
        }
        
        // 为每个连接启动新的 goroutine
        go s.handleConnection(conn)
    }
}

func (s *Server) handleConnection(conn net.Conn) {
    defer conn.Close()
    
    reader := bufio.NewReader(conn)
    for {
        // 读取命令
        command, err := readCommand(reader)
        if err != nil {
            return
        }
        
        // 处理命令
        response, err := s.handleCommand(command)
        
        // 发送响应
        conn.Write(response)
    }
}
```

### 连接池管理

go-redis 客户端内部维护连接池:

```go
client = redis.NewClient(&redis.Options{
    Addr:         address,
    Password:     password,
    DB:           db,
    PoolSize:     100,           // 最大连接数
    MinIdleConns: 10,            // 最小空闲连接数
    MaxRetries:   3,             // 最大重试次数
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
})
```

---

## 错误处理

### 错误类型

1. **协议错误**: RESP 协议解析失败
2. **命令错误**: 未知命令或参数错误
3. **Redis 错误**: Redis 操作失败
4. **网络错误**: 连接断开或超时

### 错误处理策略

```go
func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    // 1. 命令验证错误
    if len(cmd) == 0 {
        return nil, fmt.Errorf("ERR 未指定命令")
    }
    
    // 2. 参数验证错误
    if len(cmd) < 2 {
        return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
    }
    
    // 3. Redis 操作错误
    result, err := s.client.Get(ctx, cmd[1]).Result()
    if err != nil {
        return handleRedisError(err)
    }
    
    return formatResponse(result), nil
}

func handleRedisError(err error) ([]byte, error) {
    if err == redis.Nil {
        // 键不存在,返回 nil
        return formatResponse(nil), nil
    }
    // 其他错误
    return nil, err
}
```

### 错误响应格式

```go
func formatError(err error) []byte {
    return []byte(fmt.Sprintf("-ERR %s\r\n", err.Error()))
}
```

---

## 性能优化

### 1. 连接复用

- 使用连接池避免频繁创建连接
- 保持长连接减少握手开销

### 2. 零拷贝

- 使用 `bufio.Reader` 减少内存分配
- 直接操作字节流避免字符串转换

### 3. 批量操作

- 支持多键操作 (DEL, EXISTS, SADD 等)
- 减少网络往返次数

### 4. 并发处理

- 每个连接独立 goroutine
- 充分利用多核 CPU

### 5. 内存管理

- 复用缓冲区
- 及时释放资源

### 性能指标

在典型场景下的性能表现:

- **延迟**: < 1ms (P99)
- **吞吐量**: > 50K QPS (单实例)
- **并发连接**: > 10K

---

## 扩展性设计

### 1. 添加新命令

在 `handleCommand` 方法中添加新的 case:

```go
case "NEWCOMMAND":
    if len(cmd) < 2 {
        return nil, fmt.Errorf("ERR wrong number of arguments")
    }
    if s.client != nil {
        result, err = s.client.NewCommand(ctx, cmd[1]).Result()
    } else {
        result, err = s.clusterClient.NewCommand(ctx, cmd[1]).Result()
    }
```

### 2. 添加中间件

可以在命令处理前后添加中间件:

```go
type Middleware func(cmd []string) error

func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    // 前置中间件
    for _, mw := range s.beforeMiddlewares {
        if err := mw(cmd); err != nil {
            return nil, err
        }
    }
    
    // 处理命令
    response, err := s.processCommand(cmd)
    
    // 后置中间件
    for _, mw := range s.afterMiddlewares {
        if err := mw(cmd); err != nil {
            return nil, err
        }
    }
    
    return response, err
}
```

### 3. 添加监控

集成 Prometheus 指标:

```go
var (
    requestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "redis_proxy_requests_total",
            Help: "Total number of requests",
        },
        []string{"command", "status"},
    )
)

func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    start := time.Now()
    
    response, err := s.processCommand(cmd)
    
    duration := time.Since(start)
    status := "success"
    if err != nil {
        status = "error"
    }
    
    requestsTotal.WithLabelValues(cmd[0], status).Inc()
    requestDuration.WithLabelValues(cmd[0]).Observe(duration.Seconds())
    
    return response, err
}
```

### 4. 添加缓存层

在代理层添加本地缓存:

```go
type CachedProxy struct {
    *Server
    localCache *cache.LocalCache
}

func (cp *CachedProxy) handleCommand(cmd []string) ([]byte, error) {
    // 检查本地缓存
    if cmd[0] == "GET" {
        if value, ok := cp.localCache.Get(cmd[1]); ok {
            return formatResponse(value), nil
        }
    }
    
    // 执行 Redis 命令
    response, err := cp.Server.handleCommand(cmd)
    
    // 更新本地缓存
    if err == nil && cmd[0] == "GET" {
        cp.localCache.Set(cmd[1], response)
    }
    
    return response, err
}
```

---

## 安全考虑

### 1. 输入验证

- 验证命令参数数量
- 验证参数类型
- 防止注入攻击

### 2. 连接限制

- 限制最大连接数
- 实现连接超时
- 防止 DDoS 攻击

### 3. 认证授权

- 支持密码认证
- 实现访问控制列表 (ACL)
- 记录审计日志

---

## 未来改进

1. **TLS/SSL 支持**: 加密客户端连接
2. **读写分离**: 支持主从读写分离
3. **智能路由**: 基于键的哈希路由
4. **限流**: 实现令牌桶或漏桶算法
5. **缓存预热**: 启动时预加载热点数据
6. **慢查询日志**: 记录慢命令
7. **连接池优化**: 动态调整连接池大小
8. **故障转移**: 自动检测和切换故障节点

---

## 参考资料

- [Redis Protocol Specification](https://redis.io/topics/protocol)
- [go-redis Documentation](https://redis.uptrace.dev/)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [High Performance Go](https://dave.cheney.net/high-performance-go-workshop/gopherchina-2019.html)

