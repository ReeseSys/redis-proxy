# 部署指南

本文档详细说明如何在不同环境中部署 Redis Proxy。

## 目录

- [本地开发环境](#本地开发环境)
- [Docker 部署](#docker-部署)
- [Docker Compose 部署](#docker-compose-部署)
- [Kubernetes 部署](#kubernetes-部署)
- [生产环境配置](#生产环境配置)
- [监控和日志](#监控和日志)
- [性能调优](#性能调优)

---

## 本地开发环境

### 前置要求

- Go 1.23.5+
- Redis 服务器

### 步骤

1. **克隆项目**

```bash
git clone <repository-url>
cd redis-proxy
```

2. **安装依赖**

```bash
go mod download
```

3. **配置环境变量**

创建 `.env` 文件:

```bash
cp .env.example .env
```

编辑 `.env` 文件:

```env
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0
```

4. **运行服务**

```bash
go run main.go
```

5. **测试连接**

```bash
redis-cli -p 16379
127.0.0.1:16379> PING
PONG
```

---

## Docker 部署

### 构建镜像

```bash
docker build -t redis-proxy:latest .
```

### 运行容器

#### 单节点模式

```bash
docker run -d \
  --name redis-proxy \
  -p 16379:16379 \
  -e REDIS_HOST=your_redis_host \
  -e REDIS_PORT=6379 \
  -e REDIS_PASSWORD=your_password \
  -e REDIS_DB=0 \
  redis-proxy:latest
```

#### 集群模式

```bash
docker run -d \
  --name redis-proxy \
  -p 16379:16379 \
  -e REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3 \
  -e REDIS_PORT=6379,6379,6379 \
  -e REDIS_PASSWORD=your_password \
  -e REDIS_DB=0 \
  redis-proxy:latest
```

### 查看日志

```bash
docker logs -f redis-proxy
```

### 停止和删除容器

```bash
docker stop redis-proxy
docker rm redis-proxy
```

---

## Docker Compose 部署

### 创建 docker-compose.yml

#### 单节点模式

```yaml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    container_name: redis
    ports:
      - "6379:6379"
    command: redis-server --requirepass your_password
    volumes:
      - redis-data:/data
    networks:
      - redis-network

  redis-proxy:
    build: .
    container_name: redis-proxy
    ports:
      - "16379:16379"
    environment:
      - REDIS_HOST=redis
      - REDIS_PORT=6379
      - REDIS_PASSWORD=your_password
      - REDIS_DB=0
    depends_on:
      - redis
    networks:
      - redis-network
    restart: unless-stopped

volumes:
  redis-data:

networks:
  redis-network:
    driver: bridge
```

#### 集群模式

```yaml
version: '3.8'

services:
  redis-node-1:
    image: redis:7-alpine
    container_name: redis-node-1
    ports:
      - "7001:6379"
    command: redis-server --cluster-enabled yes --cluster-config-file nodes.conf --cluster-node-timeout 5000 --appendonly yes --requirepass your_password
    volumes:
      - redis-node-1-data:/data
    networks:
      - redis-cluster-network

  redis-node-2:
    image: redis:7-alpine
    container_name: redis-node-2
    ports:
      - "7002:6379"
    command: redis-server --cluster-enabled yes --cluster-config-file nodes.conf --cluster-node-timeout 5000 --appendonly yes --requirepass your_password
    volumes:
      - redis-node-2-data:/data
    networks:
      - redis-cluster-network

  redis-node-3:
    image: redis:7-alpine
    container_name: redis-node-3
    ports:
      - "7003:6379"
    command: redis-server --cluster-enabled yes --cluster-config-file nodes.conf --cluster-node-timeout 5000 --appendonly yes --requirepass your_password
    volumes:
      - redis-node-3-data:/data
    networks:
      - redis-cluster-network

  redis-proxy:
    build: .
    container_name: redis-proxy
    ports:
      - "16379:16379"
    environment:
      - REDIS_HOST=redis-node-1,redis-node-2,redis-node-3
      - REDIS_PORT=6379,6379,6379
      - REDIS_PASSWORD=your_password
      - REDIS_DB=0
    depends_on:
      - redis-node-1
      - redis-node-2
      - redis-node-3
    networks:
      - redis-cluster-network
    restart: unless-stopped

volumes:
  redis-node-1-data:
  redis-node-2-data:
  redis-node-3-data:

networks:
  redis-cluster-network:
    driver: bridge
```

### 启动服务

```bash
docker-compose up -d
```

### 查看服务状态

```bash
docker-compose ps
```

### 查看日志

```bash
docker-compose logs -f redis-proxy
```

### 停止服务

```bash
docker-compose down
```

### 停止并删除数据

```bash
docker-compose down -v
```

---

## Kubernetes 部署

### 创建 ConfigMap

`redis-proxy-config.yaml`:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: redis-proxy-config
  namespace: default
data:
  REDIS_HOST: "redis-service"
  REDIS_PORT: "6379"
  REDIS_DB: "0"
```

### 创建 Secret

```bash
kubectl create secret generic redis-proxy-secret \
  --from-literal=REDIS_PASSWORD=your_password
```

### 创建 Deployment

`redis-proxy-deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis-proxy
  namespace: default
  labels:
    app: redis-proxy
spec:
  replicas: 3
  selector:
    matchLabels:
      app: redis-proxy
  template:
    metadata:
      labels:
        app: redis-proxy
    spec:
      containers:
      - name: redis-proxy
        image: redis-proxy:latest
        imagePullPolicy: IfNotPresent
        ports:
        - containerPort: 16379
          name: proxy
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
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
        livenessProbe:
          tcpSocket:
            port: 16379
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          tcpSocket:
            port: 16379
          initialDelaySeconds: 5
          periodSeconds: 5
```

### 创建 Service

`redis-proxy-service.yaml`:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: redis-proxy-service
  namespace: default
  labels:
    app: redis-proxy
spec:
  type: LoadBalancer
  ports:
  - port: 16379
    targetPort: 16379
    protocol: TCP
    name: proxy
  selector:
    app: redis-proxy
```

### 部署到 Kubernetes

```bash
# 创建 ConfigMap
kubectl apply -f redis-proxy-config.yaml

# 创建 Secret
kubectl create secret generic redis-proxy-secret \
  --from-literal=REDIS_PASSWORD=your_password

# 部署应用
kubectl apply -f redis-proxy-deployment.yaml

# 创建服务
kubectl apply -f redis-proxy-service.yaml
```

### 查看部署状态

```bash
# 查看 Pods
kubectl get pods -l app=redis-proxy

# 查看服务
kubectl get svc redis-proxy-service

# 查看日志
kubectl logs -f deployment/redis-proxy
```

### 扩缩容

```bash
# 扩展到 5 个副本
kubectl scale deployment redis-proxy --replicas=5

# 查看扩展状态
kubectl get pods -l app=redis-proxy
```

---

## 生产环境配置

### 环境变量配置

生产环境建议使用以下配置:

```env
# Redis 配置
REDIS_HOST=prod-redis-cluster-1.example.com,prod-redis-cluster-2.example.com,prod-redis-cluster-3.example.com
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=<strong-password>
REDIS_DB=0

# 日志级别
LOG_LEVEL=info

# 性能配置
MAX_CONNECTIONS=10000
CONNECTION_TIMEOUT=5s
READ_TIMEOUT=3s
WRITE_TIMEOUT=3s
```

### 安全配置

1. **使用强密码**

```env
REDIS_PASSWORD=$(openssl rand -base64 32)
```

2. **限制网络访问**

使用防火墙规则限制只有授权的 IP 可以访问:

```bash
# iptables 示例
iptables -A INPUT -p tcp --dport 16379 -s 192.168.1.0/24 -j ACCEPT
iptables -A INPUT -p tcp --dport 16379 -j DROP
```

3. **使用 TLS/SSL**

建议在生产环境中使用 TLS 加密连接(需要修改代码支持)。

### 高可用配置

1. **使用负载均衡器**

```
客户端 -> 负载均衡器 -> Redis Proxy (多实例) -> Redis 集群
```

2. **健康检查**

配置负载均衡器的健康检查:

```yaml
health_check:
  protocol: tcp
  port: 16379
  interval: 10s
  timeout: 5s
  healthy_threshold: 2
  unhealthy_threshold: 3
```

### 资源限制

#### Docker

```bash
docker run -d \
  --name redis-proxy \
  --memory="512m" \
  --memory-swap="1g" \
  --cpus="1.0" \
  -p 16379:16379 \
  redis-proxy:latest
```

#### Kubernetes

```yaml
resources:
  requests:
    memory: "256Mi"
    cpu: "250m"
  limits:
    memory: "512Mi"
    cpu: "500m"
```

---

## 监控和日志

### 日志收集

#### Docker 日志

```bash
# 查看实时日志
docker logs -f redis-proxy

# 导出日志
docker logs redis-proxy > redis-proxy.log 2>&1
```

#### Kubernetes 日志

```bash
# 查看实时日志
kubectl logs -f deployment/redis-proxy

# 导出日志
kubectl logs deployment/redis-proxy > redis-proxy.log
```

### 日志聚合

使用 ELK Stack 或类似工具收集和分析日志:

```yaml
# Filebeat 配置示例
filebeat.inputs:
- type: container
  paths:
    - '/var/lib/docker/containers/*/*.log'
  processors:
  - add_kubernetes_metadata:
      host: ${NODE_NAME}
      matchers:
      - logs_path:
          logs_path: "/var/lib/docker/containers/"

output.elasticsearch:
  hosts: ["elasticsearch:9200"]
```

### 监控指标

建议监控以下指标:

1. **连接数**: 当前活跃连接数
2. **请求速率**: 每秒请求数 (QPS)
3. **响应时间**: 平均响应时间和 P99 延迟
4. **错误率**: 错误请求占比
5. **资源使用**: CPU、内存、网络 I/O

### Prometheus 集成

添加 Prometheus 指标导出(需要修改代码):

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

// 定义指标
var (
    requestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "redis_proxy_requests_total",
            Help: "Total number of requests",
        },
        []string{"command", "status"},
    )
    
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "redis_proxy_request_duration_seconds",
            Help: "Request duration in seconds",
        },
        []string{"command"},
    )
)

// 注册指标
func init() {
    prometheus.MustRegister(requestsTotal)
    prometheus.MustRegister(requestDuration)
}

// 暴露指标端点
http.Handle("/metrics", promhttp.Handler())
go http.ListenAndServe(":9090", nil)
```

---

## 性能调优

### 系统参数

#### Linux 内核参数

编辑 `/etc/sysctl.conf`:

```bash
# 增加最大文件描述符数
fs.file-max = 65536

# TCP 优化
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 65535
net.ipv4.tcp_fin_timeout = 30
net.ipv4.tcp_keepalive_time = 300
net.ipv4.tcp_tw_reuse = 1

# 应用配置
sysctl -p
```

#### 文件描述符限制

编辑 `/etc/security/limits.conf`:

```
* soft nofile 65536
* hard nofile 65536
```

### Go 运行时优化

```bash
# 设置 GOMAXPROCS
export GOMAXPROCS=$(nproc)

# 调整 GC 参数
export GOGC=100

# 启用 CPU 性能分析
go run -cpuprofile=cpu.prof main.go
```

### Redis 连接池配置

修改 `cache/redis_cache.go`:

```go
client = redis.NewClient(&redis.Options{
    Addr:         address,
    Password:     conf.Password,
    DB:           conf.DB,
    PoolSize:     100,           // 连接池大小
    MinIdleConns: 10,            // 最小空闲连接数
    MaxRetries:   3,             // 最大重试次数
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
    PoolTimeout:  4 * time.Second,
})
```

### 性能测试

使用 redis-benchmark 进行压力测试:

```bash
# 基础测试
redis-benchmark -h 127.0.0.1 -p 16379 -c 100 -n 100000

# 指定命令测试
redis-benchmark -h 127.0.0.1 -p 16379 -t set,get -c 100 -n 100000

# 管道测试
redis-benchmark -h 127.0.0.1 -p 16379 -c 100 -n 100000 -P 16
```

---

## 故障排查

### 常见问题

#### 1. 连接超时

**症状**: 客户端连接超时

**排查步骤**:
```bash
# 检查服务是否运行
docker ps | grep redis-proxy

# 检查端口是否监听
netstat -tlnp | grep 16379

# 检查防火墙
iptables -L -n | grep 16379

# 测试连接
telnet localhost 16379
```

#### 2. 内存溢出

**症状**: 容器被 OOM Killer 杀死

**解决方案**:
- 增加内存限制
- 优化代码减少内存使用
- 启用 Go GC 调优

```bash
# 查看内存使用
docker stats redis-proxy

# 增加内存限制
docker update --memory="1g" redis-proxy
```

#### 3. CPU 使用率高

**症状**: CPU 使用率持续高于 80%

**排查步骤**:
```bash
# 查看 CPU 使用
docker stats redis-proxy

# 生成 CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile

# 查看 goroutine
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

### 日志分析

查看错误日志:

```bash
# Docker
docker logs redis-proxy 2>&1 | grep -i error

# Kubernetes
kubectl logs deployment/redis-proxy | grep -i error
```

---

## 备份和恢复

### 配置备份

```bash
# 备份环境变量
docker exec redis-proxy env > redis-proxy-env.backup

# 备份 Kubernetes 配置
kubectl get configmap redis-proxy-config -o yaml > redis-proxy-config.backup.yaml
kubectl get secret redis-proxy-secret -o yaml > redis-proxy-secret.backup.yaml
```

### 恢复

```bash
# 恢复 Kubernetes 配置
kubectl apply -f redis-proxy-config.backup.yaml
kubectl apply -f redis-proxy-secret.backup.yaml
```

---

## 升级和回滚

### Docker 升级

```bash
# 拉取新镜像
docker pull redis-proxy:new-version

# 停止旧容器
docker stop redis-proxy

# 启动新容器
docker run -d \
  --name redis-proxy \
  -p 16379:16379 \
  --env-file .env \
  redis-proxy:new-version
```

### Kubernetes 滚动更新

```bash
# 更新镜像
kubectl set image deployment/redis-proxy \
  redis-proxy=redis-proxy:new-version

# 查看更新状态
kubectl rollout status deployment/redis-proxy

# 回滚
kubectl rollout undo deployment/redis-proxy

# 回滚到指定版本
kubectl rollout undo deployment/redis-proxy --to-revision=2
```

---

## 安全加固

1. **最小权限原则**: 使用非 root 用户运行
2. **网络隔离**: 使用 VPC 或 Network Policy
3. **定期更新**: 及时更新依赖和基础镜像
4. **审计日志**: 记录所有访问和操作
5. **加密传输**: 使用 TLS/SSL
6. **密钥管理**: 使用 Vault 或 Secrets Manager

---

## 更多资源

- [Docker 官方文档](https://docs.docker.com/)
- [Kubernetes 官方文档](https://kubernetes.io/docs/)
- [Redis 官方文档](https://redis.io/documentation)
- [Go 性能优化](https://golang.org/doc/diagnostics.html)

