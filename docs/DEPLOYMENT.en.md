# Deployment Guide

This document details how to deploy Redis Proxy in different environments.

## Table of Contents

- [Local Development Environment](#local-development-environment)
- [Docker Deployment](#docker-deployment)
- [Docker Compose Deployment](#docker-compose-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Production Environment Configuration](#production-environment-configuration)
- [Monitoring and Logging](#monitoring-and-logging)
- [Performance Tuning](#performance-tuning)

---

## Local Development Environment

### Prerequisites

- Go 1.23.5+
- Redis Server

### Steps

1. **Clone the project**

```bash
git clone <repository-url>
cd redis-proxy
```

2. **Install dependencies**

```bash
go mod download
```

3. **Configure environment variables**

Create a `.env` file:

```bash
cp .env.example .env
```

Edit the `.env` file:

```env
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0
```

4. **Run the service**

```bash
go run main.go
```

5. **Test the connection**

```bash
redis-cli -p 16379
127.0.0.1:16379> PING
PONG
```

---

## Docker Deployment

### Build the image

```bash
docker build -t redis-proxy:latest .
```

### Run the container

#### Single Node Mode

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

#### Cluster Mode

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

### View logs

```bash
docker logs -f redis-proxy
```

### Stop and remove the container

```bash
docker stop redis-proxy
docker rm redis-proxy
```

---

## Docker Compose Deployment

### Create docker-compose.yml

#### Single Node Mode

```yaml
version: "3.8"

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

#### Cluster Mode

```yaml
version: "3.8"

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

### Start services

```bash
docker-compose up -d
```

### Check service status

```bash
docker-compose ps
```

### View logs

```bash
docker-compose logs -f redis-proxy
```

### Stop services

```bash
docker-compose down
```

### Stop and remove data

```bash
docker-compose down -v
```

---

## Kubernetes Deployment

### Create ConfigMap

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

### Create Secret

```bash
kubectl create secret generic redis-proxy-secret \
  --from-literal=REDIS_PASSWORD=your_password
```

### Create Deployment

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

### Create Service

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

### Deploy to Kubernetes

```bash
# Create ConfigMap
kubectl apply -f redis-proxy-config.yaml

# Create Secret
kubectl create secret generic redis-proxy-secret \
  --from-literal=REDIS_PASSWORD=your_password

# Deploy the application
kubectl apply -f redis-proxy-deployment.yaml

# Create the service
kubectl apply -f redis-proxy-service.yaml
```

### Check deployment status

```bash
# Check Pods
kubectl get pods -l app=redis-proxy

# Check Service
kubectl get svc redis-proxy-service

# Check logs
kubectl logs -f deployment/redis-proxy
```

### Scaling

```bash
# Scale to 5 replicas
kubectl scale deployment redis-proxy --replicas=5

# Check scaling status
kubectl get pods -l app=redis-proxy
```

---

## Production Environment Configuration

### Environment Variable Configuration

The following configuration is recommended for production environments:

```env
# Redis Configuration
REDIS_HOST=prod-redis-cluster-1.example.com,prod-redis-cluster-2.example.com,prod-redis-cluster-3.example.com
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=<strong-password>
REDIS_DB=0

# Log Level
LOG_LEVEL=info

# Performance Configuration
MAX_CONNECTIONS=10000
CONNECTION_TIMEOUT=5s
READ_TIMEOUT=3s
WRITE_TIMEOUT=3s
```

### Security Configuration

1. **Use a strong password**

```env
REDIS_PASSWORD=$(openssl rand -base64 32)
```

2. **Restrict network access**

Use firewall rules to restrict access to authorized IPs only:

```bash
# iptables example
iptables -A INPUT -p tcp --dport 16379 -s 192.168.1.0/24 -j ACCEPT
iptables -A INPUT -p tcp --dport 16379 -j DROP
```

3. **Use TLS/SSL**

It is recommended to use TLS to encrypt connections in production environments (requires code modification for support).

### High Availability Configuration

1. **Use a load balancer**

```
Client -> Load Balancer -> Redis Proxy (multiple instances) -> Redis Cluster
```

2. **Health checks**

Configure load balancer health checks:

```yaml
health_check:
  protocol: tcp
  port: 16379
  interval: 10s
  timeout: 5s
  healthy_threshold: 2
  unhealthy_threshold: 3
```

### Resource Limits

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

## Monitoring and Logging

### Log Collection

#### Docker Logs

```bash
# View real-time logs
docker logs -f redis-proxy

# Export logs
docker logs redis-proxy > redis-proxy.log 2>&1
```

#### Kubernetes Logs

```bash
# View real-time logs
kubectl logs -f deployment/redis-proxy

# Export logs
kubectl logs deployment/redis-proxy > redis-proxy.log
```

### Log Aggregation

Use the ELK Stack or similar tools to collect and analyze logs:

```yaml
# Filebeat configuration example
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

### Monitoring Metrics

It is recommended to monitor the following metrics:

1. **Connections**: Current number of active connections
2. **Request Rate**: Requests per second (QPS)
3. **Response Time**: Average response time and P99 latency
4. **Error Rate**: Percentage of erroneous requests
5. **Resource Usage**: CPU, memory, network I/O

### Prometheus Integration

Add Prometheus metrics export (requires code modification):

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

// Define metrics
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

// Register metrics
func init() {
    prometheus.MustRegister(requestsTotal)
    prometheus.MustRegister(requestDuration)
}

// Expose metrics endpoint
http.Handle("/metrics", promhttp.Handler())
go http.ListenAndServe(":9090", nil)
```

---

## Performance Tuning

### System Parameters

#### Linux Kernel Parameters

Edit `/etc/sysctl.conf`:

```bash
# Increase max file descriptors
fs.file-max = 65536

# TCP optimization
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 65535
net.ipv4.tcp_fin_timeout = 30
net.ipv4.tcp_keepalive_time = 300
net.ipv4.tcp_tw_reuse = 1

# Apply configuration
sysctl -p
```

#### File Descriptor Limits

Edit `/etc/security/limits.conf`:

```
* soft nofile 65536
* hard nofile 65536
```

### Go Runtime Optimization

```bash
# Set GOMAXPROCS
export GOMAXPROCS=$(nproc)

# Adjust GC parameters
export GOGC=100

# Enable CPU profiling
go run -cpuprofile=cpu.prof main.go
```

### Redis Connection Pool Configuration

Modify `cache/redis_cache.go`:

```go
client = redis.NewClient(&redis.Options{
    Addr:         address,
    Password:     conf.Password,
    DB:           conf.DB,
    PoolSize:     100,           // Connection pool size
    MinIdleConns: 10,            // Minimum idle connections
    MaxRetries:   3,             // Maximum retries
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
    PoolTimeout:  4 * time.Second,
})
```

### Performance Testing

Use redis-benchmark for stress testing:

```bash
# Basic test
redis-benchmark -h 127.0.0.1 -p 16379 -c 100 -n 100000

# Test specific commands
redis-benchmark -h 127.0.0.1 -p 16379 -t set,get -c 100 -n 100000

# Pipelining test
redis-benchmark -h 127.0.0.1 -p 16379 -c 100 -n 100000 -P 16
```

---

## Troubleshooting

### Common Problems

#### 1. Connection Timeout

**Symptom**: Client connection times out

**Troubleshooting steps**:
```bash
# Check if the service is running
docker ps | grep redis-proxy

# Check if the port is listening
netstat -tlnp | grep 16379

# Check firewall
iptables -L -n | grep 16379

# Test connection
telnet localhost 16379
```

#### 2. Out of Memory

**Symptom**: Container is killed by OOM Killer

**Solution**:
- Increase memory limit
- Optimize code to reduce memory usage
- Enable Go GC tuning

```bash
# Check memory usage
docker stats redis-proxy

# Increase memory limit
docker update --memory="1g" redis-proxy
```

#### 3. High CPU Usage

**Symptom**: CPU usage is consistently above 80%

**Troubleshooting steps**:
```bash
# Check CPU usage
docker stats redis-proxy

# Generate CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile

# Check goroutines
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

### Log Analysis

Check error logs:

```bash
# Docker
docker logs redis-proxy 2>&1 | grep -i error

# Kubernetes
kubectl logs deployment/redis-proxy | grep -i error
```

---

## Backup and Restore

### Configuration Backup

```bash
# Backup environment variables
docker exec redis-proxy env > redis-proxy-env.backup

# Backup Kubernetes configuration
kubectl get configmap redis-proxy-config -o yaml > redis-proxy-config.backup.yaml
kubectl get secret redis-proxy-secret -o yaml > redis-proxy-secret.backup.yaml
```

### Restore

```bash
# Restore Kubernetes configuration
kubectl apply -f redis-proxy-config.backup.yaml
kubectl apply -f redis-proxy-secret.backup.yaml
```

---

## Upgrade and Rollback

### Docker Upgrade

```bash
# Pull new image
docker pull redis-proxy:new-version

# Stop old container
docker stop redis-proxy

# Start new container
docker run -d \
  --name redis-proxy \
  -p 16379:16379 \
  --env-file .env \
  redis-proxy:new-version
```

### Kubernetes Rolling Update

```bash
# Update image
kubectl set image deployment/redis-proxy \
  redis-proxy=redis-proxy:new-version

# Check update status
kubectl rollout status deployment/redis-proxy

# Rollback
kubectl rollout undo deployment/redis-proxy

# Rollback to a specific revision
kubectl rollout undo deployment/redis-proxy --to-revision=2
```

---

## Security Hardening

1. **Principle of least privilege**: Run as a non-root user
2. **Network isolation**: Use VPC or Network Policy
3. **Regular updates**: Update dependencies and base images in a timely manner
4. **Audit logs**: Record all access and operations
5. **Encrypted transmission**: Use TLS/SSL
6. **Key management**: Use Vault or Secrets Manager

---

## More Resources

- [Docker Official Documentation](https://docs.docker.com/)
- [Kubernetes Official Documentation](https://kubernetes.io/docs/)
- [Redis Official Documentation](https://redis.io/documentation)
- [Go Performance Tuning](https://golang.org/doc/diagnostics.html)
