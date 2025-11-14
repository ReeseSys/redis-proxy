# 配置文档

本文档详细说明 Redis Proxy 的配置选项和使用方法。

## 目录

- [环境变量配置](#环境变量配置)
- [配置文件](#配置文件)
- [单节点模式配置](#单节点模式配置)
- [集群模式配置](#集群模式配置)
- [高级配置](#高级配置)
- [配置示例](#配置示例)

---

## 环境变量配置

Redis Proxy 通过环境变量进行配置。可以通过以下方式设置:

1. 创建 `.env` 文件
2. 在 shell 中导出环境变量
3. 在 Docker/Kubernetes 中设置环境变量

### 核心配置项

| 环境变量 | 说明 | 默认值 | 必填 |
|---------|------|--------|------|
| `REDIS_HOST` | Redis 服务器地址 | `127.0.0.1` | 是 |
| `REDIS_PORT` | Redis 服务器端口 | `6379` | 是 |
| `REDIS_PASSWORD` | Redis 密码 | `password` | 否 |
| `REDIS_DB` | Redis 数据库编号 (0-15) | `0` | 否 |

---

## 配置文件

### .env 文件

在项目根目录创建 `.env` 文件:

```env
# Redis 配置
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0
```

### 加载优先级

配置加载的优先级顺序(从高到低):

1. 系统环境变量
2. `.env` 文件
3. 代码中的默认值

---

## 单节点模式配置

### 基本配置

```env
# Redis 单节点配置
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=mypassword
REDIS_DB=0
```

### 本地开发环境

```env
# 本地 Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### 远程服务器

```env
# 远程 Redis 服务器
REDIS_HOST=redis.example.com
REDIS_PORT=6379
REDIS_PASSWORD=strong_password_here
REDIS_DB=0
```

### Docker 环境

```env
# Docker 容器名作为主机名
REDIS_HOST=redis-container
REDIS_PORT=6379
REDIS_PASSWORD=dockerpassword
REDIS_DB=0
```

---

## 集群模式配置

### 基本配置

集群模式下,使用逗号分隔多个节点地址:

```env
# Redis 集群配置
REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=cluster_password
REDIS_DB=0
```

### 重要说明

1. **端口一致性**: 集群模式下,所有节点的端口必须相同
2. **数据库限制**: 集群模式不支持多数据库,`REDIS_DB` 参数将被忽略
3. **节点数量**: 建议至少 3 个节点以保证高可用性

### 示例配置

#### 3 节点集群

```env
REDIS_HOST=node1.redis.local,node2.redis.local,node3.redis.local
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=cluster123
REDIS_DB=0
```

#### 6 节点集群 (3 主 3 从)

```env
REDIS_HOST=master1.redis.local,master2.redis.local,master3.redis.local,slave1.redis.local,slave2.redis.local,slave3.redis.local
REDIS_PORT=6379,6379,6379,6379,6379,6379
REDIS_PASSWORD=cluster123
REDIS_DB=0
```

---

## 高级配置

### 连接池配置

连接池配置在代码中设置 (`cache/redis_cache.go`):

```go
client = redis.NewClient(&redis.Options{
    Addr:         address,
    Password:     password,
    DB:           db,
    
    // 连接池配置
    PoolSize:     100,              // 最大连接数
    MinIdleConns: 10,               // 最小空闲连接数
    MaxRetries:   3,                // 最大重试次数
    
    // 超时配置
    DialTimeout:  5 * time.Second,  // 连接超时
    ReadTimeout:  3 * time.Second,  // 读取超时
    WriteTimeout: 3 * time.Second,  // 写入超时
    PoolTimeout:  4 * time.Second,  // 连接池超时
})
```

### 集群配置

集群模式的额外配置 (`cache/redis_cache.go`):

```go
clusterClient = redis.NewClusterClient(&redis.ClusterOptions{
    Addrs:         addressList,
    Password:      password,
    
    // 集群特定配置
    RouteRandomly: true,            // 随机路由
    MaxRetries:    5,               // 最大重试次数
    ReadOnly:      true,            // 允许从副本读取
    
    // 超时配置
    DialTimeout:   3 * time.Second,
    ReadTimeout:   2 * time.Second,
    WriteTimeout:  2 * time.Second,
})
```

---

## 配置示例

### 开发环境

```env
# 开发环境配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=dev123
REDIS_DB=0
```

### 测试环境

```env
# 测试环境配置
REDIS_HOST=test-redis.internal
REDIS_PORT=6379
REDIS_PASSWORD=test_password_123
REDIS_DB=1
```

### 预发布环境

```env
# 预发布环境配置 (集群)
REDIS_HOST=staging-redis-1.internal,staging-redis-2.internal,staging-redis-3.internal
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=staging_secure_password
REDIS_DB=0
```

### 生产环境

```env
# 生产环境配置 (集群)
REDIS_HOST=prod-redis-1.example.com,prod-redis-2.example.com,prod-redis-3.example.com,prod-redis-4.example.com,prod-redis-5.example.com,prod-redis-6.example.com
REDIS_PORT=6379,6379,6379,6379,6379,6379
REDIS_PASSWORD=very_strong_production_password_here
REDIS_DB=0
```

---

## Docker 配置

### docker run 方式

```bash
docker run -d \
  --name redis-proxy \
  -p 16379:16379 \
  -e REDIS_HOST=redis.example.com \
  -e REDIS_PORT=6379 \
  -e REDIS_PASSWORD=mypassword \
  -e REDIS_DB=0 \
  redis-proxy:latest
```

### docker-compose 方式

```yaml
version: '3.8'

services:
  redis-proxy:
    image: redis-proxy:latest
    ports:
      - "16379:16379"
    environment:
      REDIS_HOST: redis
      REDIS_PORT: 6379
      REDIS_PASSWORD: mypassword
      REDIS_DB: 0
```

### 使用 .env 文件

```yaml
version: '3.8'

services:
  redis-proxy:
    image: redis-proxy:latest
    ports:
      - "16379:16379"
    env_file:
      - .env
```

---

## Kubernetes 配置

### ConfigMap

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: redis-proxy-config
data:
  REDIS_HOST: "redis-service.default.svc.cluster.local"
  REDIS_PORT: "6379"
  REDIS_DB: "0"
```

### Secret

```bash
kubectl create secret generic redis-proxy-secret \
  --from-literal=REDIS_PASSWORD=your_password
```

或使用 YAML:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: redis-proxy-secret
type: Opaque
stringData:
  REDIS_PASSWORD: your_password
```

### Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis-proxy
spec:
  replicas: 3
  template:
    spec:
      containers:
      - name: redis-proxy
        image: redis-proxy:latest
        env:
        - name: REDIS_HOST
          valueFrom:
            configMapKeyRef:
              name: redis-proxy-config
              key: REDIS_HOST
        - name: REDIS_PORT
          valueFrom:
            configMapKeyRef:
              name: redis-proxy-config
              key: REDIS_PORT
        - name: REDIS_PASSWORD
          valueFrom:
            secretKeyRef:
              name: redis-proxy-secret
              key: REDIS_PASSWORD
        - name: REDIS_DB
          valueFrom:
            configMapKeyRef:
              name: redis-proxy-config
              key: REDIS_DB
```

---

## 配置验证

### 检查配置

启动服务后,可以通过以下方式验证配置:

```bash
# 使用 redis-cli 连接
redis-cli -p 16379

# 测试连接
127.0.0.1:16379> PING
PONG

# 测试基本操作
127.0.0.1:16379> SET test "hello"
OK
127.0.0.1:16379> GET test
"hello"
```

### 查看日志

```bash
# Docker
docker logs redis-proxy

# Kubernetes
kubectl logs deployment/redis-proxy
```

---

## 常见配置问题

### 1. 连接失败

**问题**: 无法连接到 Redis

**检查项**:
- Redis 服务是否运行
- `REDIS_HOST` 和 `REDIS_PORT` 是否正确
- 网络是否可达
- 防火墙规则

**解决方案**:
```bash
# 测试 Redis 连接
redis-cli -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD ping

# 检查网络
telnet $REDIS_HOST $REDIS_PORT
```

### 2. 认证失败

**问题**: 认证错误

**检查项**:
- `REDIS_PASSWORD` 是否正确
- Redis 是否启用了密码保护

**解决方案**:
```bash
# 测试认证
redis-cli -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD ping
```

### 3. 集群配置错误

**问题**: 集群连接失败

**检查项**:
- 所有节点的端口是否一致
- 节点地址是否正确
- 集群是否正常运行

**解决方案**:
```bash
# 检查集群状态
redis-cli --cluster check $REDIS_HOST:$REDIS_PORT -a $REDIS_PASSWORD

# 查看集群信息
redis-cli -c -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD cluster info
```

### 4. 数据库选择错误

**问题**: 无法切换数据库

**检查项**:
- 是否在集群模式下使用了多数据库
- `REDIS_DB` 值是否在 0-15 范围内

**解决方案**:
- 集群模式只支持 DB 0
- 单节点模式可以使用 DB 0-15

---

## 配置最佳实践

### 1. 安全性

- ✅ 使用强密码
- ✅ 不要在代码中硬编码密码
- ✅ 使用环境变量或密钥管理系统
- ✅ 定期轮换密码
- ✅ 限制网络访问

### 2. 性能

- ✅ 根据负载调整连接池大小
- ✅ 设置合理的超时时间
- ✅ 使用集群模式提高吞吐量
- ✅ 启用连接复用

### 3. 可维护性

- ✅ 为不同环境使用不同的配置文件
- ✅ 使用版本控制管理配置(排除敏感信息)
- ✅ 添加配置注释
- ✅ 记录配置变更

### 4. 监控

- ✅ 监控连接数
- ✅ 监控响应时间
- ✅ 监控错误率
- ✅ 设置告警阈值

---

## 配置模板

### 完整的 .env 模板

```env
# ==========================================
# Redis Proxy 配置文件
# ==========================================

# ==================== Redis 配置 ====================
# 单节点模式: 填写单个地址
# 集群模式: 使用逗号分隔多个地址
REDIS_HOST=127.0.0.1

# 单节点模式: 填写单个端口
# 集群模式: 所有节点使用相同端口
REDIS_PORT=6379

# Redis 密码 (如果没有密码可以留空)
REDIS_PASSWORD=password

# Redis 数据库编号 (0-15)
# 注意: 集群模式不支持多数据库
REDIS_DB=0

# ==================== 代理配置 ====================
# 代理服务器监听端口 (默认: 16379)
# 如需修改,请在 main.go 中修改

# ==================== 日志配置 ====================
# 日志级别: debug, info, warn, error
# LOG_LEVEL=info

# ==================== 性能配置 ====================
# 最大连接数
# MAX_CONNECTIONS=10000

# 连接超时 (秒)
# CONNECTION_TIMEOUT=5

# 读取超时 (秒)
# READ_TIMEOUT=3

# 写入超时 (秒)
# WRITE_TIMEOUT=3

# ==========================================
# 配置说明:
# 1. 单节点模式示例:
#    REDIS_HOST=127.0.0.1
#    REDIS_PORT=6379
#
# 2. 集群模式示例:
#    REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3
#    REDIS_PORT=6379,6379,6379
#
# 3. 集群模式要求所有节点端口相同
# 4. 集群模式不支持多数据库 (REDIS_DB 将被忽略)
# ==========================================
```

---

## 更多信息

如需了解更多配置信息,请参考:

- [部署指南](DEPLOYMENT.md)
- [架构设计](ARCHITECTURE.md)
- [API 文档](API.md)
- [Redis 官方文档](https://redis.io/documentation)

