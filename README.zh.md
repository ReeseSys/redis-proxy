# Redis Proxy

[English Version](README.md) | [中文文档](README.zh.md)

一个用 Go 语言实现的 Redis 代理服务器，支持单节点和集群模式，实现了 RESP 协议。

## 项目简介

Redis Proxy 是一个轻量级的 Redis 代理服务，可以作为客户端和 Redis 服务器之间的中间层。它支持：

- ✅ Redis 单节点模式
- ✅ Redis 集群模式
- ✅ RESP 协议解析
- ✅ 常用 Redis 命令支持
- ✅ Docker 容器化部署
- ✅ 结构化 JSON 日志 (`zerolog`) 及慢查询警告
- ✅ Prometheus 指标 (`:9121/metrics`) 与健康检查 (`:9121/health`)

## 功能特性

### 支持的 Redis 命令

#### 基础命令
- `PING` - 测试连接
- `AUTH` - 认证
- `QUIT` - 退出连接
- `SELECT` - 选择数据库
- `INFO` - 服务器信息
- `CONFIG` - 配置管理
- `DBSIZE` - 数据库大小
- `SCAN` - 扫描键

#### 字符串操作
- `GET` - 获取值
- `SET` - 设置值
- `SETEX` - 设置值并指定过期时间
- `INCR` - 自增
- `DECR` - 自减
- `DEL` - 删除键
- `EXISTS` - 检查键是否存在
- `EXPIRE` - 设置过期时间

#### 哈希表操作
- `HGET` - 获取哈希字段值
- `HSET` - 设置哈希字段值
- `HDEL` - 删除哈希字段

#### 列表操作
- `LPUSH` - 左侧插入
- `RPUSH` - 右侧插入
- `LPOP` - 左侧弹出
- `RPOP` - 右侧弹出

#### 集合操作
- `SADD` - 添加成员
- `SREM` - 删除成员
- `SMEMBERS` - 获取所有成员

#### 有序集合操作
- `ZADD` - 添加成员
- `ZREM` - 删除成员
- `ZRANGE` - 范围查询

#### 集群命令
- `CLUSTER` - 集群信息
- `MODULE` - 模块管理

## 快速开始

### 环境要求

- Go 1.23.5 或更高版本
- Redis 服务器 (单节点或集群)
- Docker (可选，用于容器化部署)

### 安装

1. 克隆项目

```bash
git clone <repository-url>
cd redis-proxy
```

2. 安装依赖

```bash
go mod download
```

3. 配置环境变量

创建 `.env` 文件或通过 Docker Compose 传递环境变量:

```env
# Redis 单节点配置
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0

# 连接池与超时配置
REDIS_POOL_SIZE=100
REDIS_MIN_IDLE_CONNS=10
REDIS_POOL_TIMEOUT=10s
REDIS_DIAL_TIMEOUT=5s
REDIS_READ_TIMEOUT=3s
REDIS_WRITE_TIMEOUT=3s

# 日志与可观测性
LOG_LEVEL=info
LOG_SLOW_CMD_MS=200
ENABLE_POOL_STATS_LOG=true
POOL_STATS_LOG_INTERVAL=30s
METRICS_PORT=9121
```

### 运行

#### 本地运行

```bash
go run main.go
```

代理服务将在端口 `16379` 启动，HTTP 监控与健康检查服务将在端口 `9121` 启动。

#### 使用 Docker

##### 从 Docker Hub 拉取镜像

```bash
# 拉取最新版本
docker pull reesesys/redis-proxy:latest

# 运行容器
docker run -d \
  -p 16379:16379 \
  -p 9121:9121 \
  -e REDIS_HOST=your_redis_host \
  -e REDIS_PORT=6379 \
  -e REDIS_PASSWORD=your_password \
  -e REDIS_DB=0 \
  -e REDIS_POOL_SIZE=100 \
  -e REDIS_MIN_IDLE_CONNS=10 \
  -e LOG_LEVEL=info \
  -e LOG_SLOW_CMD_MS=200 \
  --name redis-proxy \
  reesesys/redis-proxy:latest
```

##### 本地构建镜像

```bash
# 使用 Makefile 构建多架构镜像并推送
make docker-build-push VERSION=latest
```

### 测试连接

使用 redis-cli 连接代理:

```bash
redis-cli -p 16379
```

测试命令:

```bash
127.0.0.1:16379> PING
PONG
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> GET mykey
"Hello"
```

## 项目结构

```
redis-proxy/
├── cache/              # 缓存层实现
│   ├── cache.go       # 缓存接口定义
│   └── redis_cache.go # Redis 缓存实现
├── config/            # 配置管理
│   └── config.go      # 配置加载和解析
├── logger/            # Zerolog 结构化日志组件
│   └── logger.go
├── metrics/           # Prometheus 指标与健康检查服务
│   └── metrics.go
├── proxy/             # 代理服务器
│   └── redis.go       # Redis 协议实现
├── main.go            # 程序入口
├── go.mod             # Go 模块定义
├── go.sum             # 依赖版本锁定
├── Dockerfile         # Docker 构建文件
└── README.md          # 项目文档
```

## 许可证

[MIT License](LICENSE)
