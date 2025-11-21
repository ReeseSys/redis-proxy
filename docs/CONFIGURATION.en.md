# Configuration Documentation

This document details the configuration options and usage for Redis Proxy.

## Table of Contents

- [Environment Variable Configuration](#environment-variable-configuration)
- [Configuration File](#configuration-file)
- [Single Node Mode Configuration](#single-node-mode-configuration)
- [Cluster Mode Configuration](#cluster-mode-configuration)
- [Advanced Configuration](#advanced-configuration)
- [Configuration Examples](#configuration-examples)

---

## Environment Variable Configuration

Redis Proxy is configured via environment variables. They can be set in the following ways:

1. Create a `.env` file
2. Export environment variables in the shell
3. Set environment variables in Docker/Kubernetes

### Core Configuration Items

| Environment Variable | Description | Default Value | Required |
|--------|------|--------|------|
| `REDIS_HOST` | Redis server address | `127.0.0.1` | Yes |
| `REDIS_PORT` | Redis server port | `6379` | Yes |
| `REDIS_PASSWORD` | Redis password | `password` | No |
| `REDIS_DB` | Redis database number (0-15) | `0` | No |

---

## Configuration File

### .env File

Create a `.env` file in the project root directory:

```env
# Redis Configuration
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0
```

### Loading Priority

The loading priority for configuration is as follows (from highest to lowest):

1. System environment variables
2. `.env` file
3. Default values in the code

---

## Single Node Mode Configuration

### Basic Configuration

```env
# Redis single node configuration
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=mypassword
REDIS_DB=0
```

### Local Development Environment

```env
# Local Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### Remote Server

```env
# Remote Redis server
REDIS_HOST=redis.example.com
REDIS_PORT=6379
REDIS_PASSWORD=strong_password_here
REDIS_DB=0
```

### Docker Environment

```env
# Docker container name as hostname
REDIS_HOST=redis-container
REDIS_PORT=6379
REDIS_PASSWORD=dockerpassword
REDIS_DB=0
```

---

## Cluster Mode Configuration

### Basic Configuration

In cluster mode, use commas to separate multiple node addresses:

```env
# Redis cluster configuration
REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=cluster_password
REDIS_DB=0
```

### Important Notes

1. **Port Consistency**: In cluster mode, all nodes must have the same port.
2. **Database Limitation**: Cluster mode does not support multiple databases; the `REDIS_DB` parameter will be ignored.
3. **Number of Nodes**: A minimum of 3 nodes is recommended to ensure high availability.

### Example Configuration

#### 3-Node Cluster

```env
REDIS_HOST=node1.redis.local,node2.redis.local,node3.redis.local
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=cluster123
REDIS_DB=0
```

#### 6-Node Cluster (3 masters, 3 slaves)

```env
REDIS_HOST=master1.redis.local,master2.redis.local,master3.redis.local,slave1.redis.local,slave2.redis.local,slave3.redis.local
REDIS_PORT=6379,6379,6379,6379,6379,6379
REDIS_PASSWORD=cluster123
REDIS_DB=0
```

---

## Advanced Configuration

### Connection Pool Configuration

Connection pool configuration is set in the code (`cache/redis_cache.go`):

```go
client = redis.NewClient(&redis.Options{
    Addr:         address,
    Password:     password,
    DB:           db,
    
    // Connection pool configuration
    PoolSize:     100,              // Maximum number of connections
    MinIdleConns: 10,               // Minimum number of idle connections
    MaxRetries:   3,                // Maximum number of retries
    
    // Timeout configuration
    DialTimeout:  5 * time.Second,  // Connection timeout
    ReadTimeout:  3 * time.Second,  // Read timeout
    WriteTimeout: 3 * time.Second,  // Write timeout
    PoolTimeout:  4 * time.Second,  // Connection pool timeout
})
```

### Cluster Configuration

Additional configuration for cluster mode (`cache/redis_cache.go`):

```go
clusterClient = redis.NewClusterClient(&redis.ClusterOptions{
    Addrs:         addressList,
    Password:      password,
    
    // Cluster-specific configuration
    RouteRandomly: true,            // Route randomly
    MaxRetries:    5,               // Maximum number of retries
    ReadOnly:      true,            // Allow reads from replicas
    
    // Timeout configuration
    DialTimeout:   3 * time.Second,
    ReadTimeout:   2 * time.Second,
    WriteTimeout:  2 * time.Second,
})
```

---

## Configuration Examples

### Development Environment

```env
# Development environment configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=dev123
REDIS_DB=0
```

### Test Environment

```env
# Test environment configuration
REDIS_HOST=test-redis.internal
REDIS_PORT=6379
REDIS_PASSWORD=test_password_123
REDIS_DB=1
```

### Staging Environment

```env
# Staging environment configuration (cluster)
REDIS_HOST=staging-redis-1.internal,staging-redis-2.internal,staging-redis-3.internal
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=staging_secure_password
REDIS_DB=0
```

### Production Environment

```env
# Production environment configuration (cluster)
REDIS_HOST=prod-redis-1.example.com,prod-redis-2.example.com,prod-redis-3.example.com,prod-redis-4.example.com,prod-redis-5.example.com,prod-redis-6.example.com
REDIS_PORT=6379,6379,6379,6379,6379,6379
REDIS_PASSWORD=very_strong_production_password_here
REDIS_DB=0
```

---

## Docker Configuration

### `docker run` Method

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

### `docker-compose` Method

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

### Using a .env file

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

## Kubernetes Configuration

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

Or using YAML:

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

## Configuration Validation

### Checking the Configuration

After starting the service, you can verify the configuration in the following ways:

```bash
# Connect using redis-cli
redis-cli -p 16379

# Test the connection
127.0.0.1:16379> PING
PONG

# Test basic operations
127.0.0.1:16379> SET test "hello"
OK
127.0.0.1:16379> GET test
"hello"
```

### Viewing Logs

```bash
# Docker
docker logs redis-proxy

# Kubernetes
kubectl logs deployment/redis-proxy
```

---

## Common Configuration Problems

### 1. Connection Failed

**Problem**: Unable to connect to Redis

**Checklist**:
- Is the Redis service running?
- Are `REDIS_HOST` and `REDIS_PORT` correct?
- Is the network reachable?
- Firewall rules

**Solution**:
```bash
# Test Redis connection
redis-cli -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD ping

# Check network
telnet $REDIS_HOST $REDIS_PORT
```

### 2. Authentication Failed

**Problem**: Authentication error

**Checklist**:
- Is `REDIS_PASSWORD` correct?
- Is password protection enabled on Redis?

**Solution**:
```bash
# Test authentication
redis-cli -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD ping
```

### 3. Cluster Configuration Error

**Problem**: Cluster connection failed

**Checklist**:
- Are the ports of all nodes consistent?
- Are the node addresses correct?
- Is the cluster running normally?

**Solution**:
```bash
# Check cluster status
redis-cli --cluster check $REDIS_HOST:$REDIS_PORT -a $REDIS_PASSWORD

# View cluster information
redis-cli -c -h $REDIS_HOST -p $REDIS_PORT -a $REDIS_PASSWORD cluster info
```

### 4. Incorrect Database Selection

**Problem**: Unable to switch databases

**Checklist**:
- Are you using multiple databases in cluster mode?
- Is the `REDIS_DB` value within the range of 0-15?

**Solution**:
- Cluster mode only supports DB 0
- Single node mode can use DB 0-15

---

## Configuration Best Practices

### 1. Security

- ✅ Use strong passwords
- ✅ Do not hardcode passwords in the code
- ✅ Use environment variables or a secret management system
- ✅ Rotate passwords regularly
- ✅ Restrict network access

### 2. Performance

- ✅ Adjust the connection pool size according to the load
- ✅ Set reasonable timeout values
- ✅ Use cluster mode to increase throughput
- ✅ Enable connection reuse

### 3. Maintainability

- ✅ Use different configuration files for different environments
- ✅ Use version control to manage configurations (excluding sensitive information)
- ✅ Add configuration comments
- ✅ Record configuration changes

### 4. Monitoring

- ✅ Monitor the number of connections
- ✅ Monitor response times
- ✅ Monitor error rates
- ✅ Set alert thresholds

---

## Configuration Template

### Complete .env Template

```env
# ==========================================
# Redis Proxy Configuration File
# ==========================================

# ==================== Redis Configuration ====================
# Single node mode: fill in a single address
# Cluster mode: use commas to separate multiple addresses
REDIS_HOST=127.0.0.1

# Single node mode: fill in a single port
# Cluster mode: all nodes use the same port
REDIS_PORT=6379

# Redis password (can be left blank if there is no password)
REDIS_PASSWORD=password

# Redis database number (0-15)
# Note: Cluster mode does not support multiple databases
REDIS_DB=0

# ==================== Proxy Configuration ====================
# Proxy server listening port (default: 16379)
# If you need to modify it, please do so in main.go

# ==================== Logging Configuration ====================
# Log level: debug, info, warn, error
# LOG_LEVEL=info

# ==================== Performance Configuration ====================
# Maximum number of connections
# MAX_CONNECTIONS=10000

# Connection timeout (seconds)
# CONNECTION_TIMEOUT=5

# Read timeout (seconds)
# READ_TIMEOUT=3

# Write timeout (seconds)
# WRITE_TIMEOUT=3

# ==========================================
# Configuration Notes:
# 1. Single node mode example:
#    REDIS_HOST=127.0.0.1
#    REDIS_PORT=6379
#
# 2. Cluster mode example:
#    REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3
#    REDIS_PORT=6379,6379,6379
#
# 3. Cluster mode requires all nodes to have the same port
# 4. Cluster mode does not support multiple databases (REDIS_DB will be ignored)
# ==========================================
```

---

## More Information

For more configuration information, please refer to:

- [Deployment Guide](DEPLOYMENT.md)
- [Architecture Design](ARCHITECTURE.md)
- [API Documentation](API.md)
- [Redis Official Documentation](https://redis.io/documentation)
