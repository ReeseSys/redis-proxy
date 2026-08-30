# Redis Proxy

[English Version](README.md) | [中文文档](README.zh.md)

A Redis proxy server implemented in Go, supporting single-node and cluster modes, and implementing the RESP protocol.

## Project Introduction

Redis Proxy is a lightweight Redis proxy service that can act as an intermediary between clients and a Redis server. It supports:

- ✅ Redis single-node mode
- ✅ Redis cluster mode
- ✅ RESP protocol parsing
- ✅ Support for common Redis commands
- ✅ Docker containerized deployment
- ✅ Structured JSON logging (`zerolog`) with slow query warnings
- ✅ Prometheus metrics (`/metrics` on `:9121`) & Health checks (`/health` on `:9121`)

## Features

### Supported Redis Commands

#### Basic Commands
- `PING` - Test the connection
- `AUTH` - Authenticate
- `QUIT` - Quit the connection
- `SELECT` - Select a database
- `INFO` - Server information
- `CONFIG` - Configuration management
- `DBSIZE` - Database size
- `SCAN` - Scan keys

#### String Operations
- `GET` - Get a value
- `SET` - Set a value
- `SETEX` - Set a value with an expiration time
- `INCR` - Increment
- `DECR` - Decrement
- `DEL` - Delete a key
- `EXISTS` - Check if a key exists
- `EXPIRE` - Set an expiration time

#### Hash Operations
- `HGET` - Get a hash field value
- `HSET` - Set a hash field value
- `HDEL` - Delete a hash field

#### List Operations
- `LPUSH` - Prepend to a list
- `RPUSH` - Append to a list
- `LPOP` - Pop from the left of a list
- `RPOP` - Pop from the right of a list

#### Set Operations
- `SADD` - Add a member
- `SREM` - Remove a member
- `SMEMBERS` - Get all members

#### Sorted Set Operations
- `ZADD` - Add a member
- `ZREM` - Remove a member
- `ZRANGE` - Query a range

#### Cluster Commands
- `CLUSTER` - Cluster information
- `MODULE` - Module management

## Quick Start

### Prerequisites

- Go 1.23.5 or later
- Redis server (single-node or cluster)
- Docker (optional, for containerized deployment)

### Installation

1. Clone the project

```bash
git clone <repository-url>
cd redis-proxy
```

2. Install dependencies

```bash
go mod download
```

3. Configure environment variables

Create a `.env` file or pass environment variables via Docker Compose:

```env
# Redis backend configuration
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0

# Connection pool & timeout settings
REDIS_POOL_SIZE=100
REDIS_MIN_IDLE_CONNS=10
REDIS_CONN_MAX_IDLE_TIME=5m
REDIS_CONN_MAX_LIFETIME=30m
REDIS_POOL_TIMEOUT=10s
REDIS_DIAL_TIMEOUT=5s
REDIS_READ_TIMEOUT=3s
REDIS_WRITE_TIMEOUT=3s

# Dedicated stream connection pool (for blocking XREAD/XREADGROUP)
REDIS_STREAM_POOL_SIZE=50
REDIS_STREAM_MIN_IDLE_CONNS=5

# Auto-Recovery Watchdog (Self-Healing on Deadlock)
ENABLE_AUTO_RECOVERY=true
AUTO_RECOVERY_MAX_FAILURES=3
AUTO_RECOVERY_CHECK_INTERVAL=5s

# Logging & Observability
LOG_LEVEL=info
LOG_SLOW_CMD_MS=200
ENABLE_POOL_STATS_LOG=true
POOL_STATS_LOG_INTERVAL=30s
METRICS_PORT=9121
```

### Running

#### Local Run

```bash
go run main.go
```

The Redis proxy service will start on port `16379`, and the HTTP metrics/health server on port `9121`.

#### Using Docker

##### Pull image from Docker Hub

```bash
# Pull the latest version
docker pull reesesys/redis-proxy:latest

# Run the container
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

##### Build image locally

```bash
# Build multi-architecture image using Makefile
make docker-build-push VERSION=latest
```

### Test Connection

Connect to the proxy using redis-cli:

```bash
redis-cli -p 16379
```

Test commands:

```bash
127.0.0.1:16379> PING
PONG
127.0.0.1:16379> SET mykey "Hello"
OK
127.0.0.1:16379> GET mykey
"Hello"
```

## Project Structure

```
redis-proxy/
├── cache/              # Cache layer implementation
│   ├── cache.go       # Cache interface definition
│   └── redis_cache.go # Redis cache implementation
├── config/            # Configuration management
│   └── config.go      # Configuration loading and parsing
├── logger/            # Zerolog structured logging helper
│   └── logger.go
├── metrics/           # Prometheus metrics & health server
│   └── metrics.go
├── proxy/             # Proxy server
│   └── redis.go       # Redis protocol implementation
├── main.go            # Program entry point
├── go.mod             # Go module definition
├── go.sum             # Dependency version lock
├── Dockerfile         # Docker build file
└── README.md          # Project documentation
```

## Configuration

### Single-node mode

```env
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=password
REDIS_DB=0
```

### Cluster mode

```env
REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3
REDIS_PORT=6379,6379,6379
REDIS_PASSWORD=password
REDIS_DB=0
```

**Note**: In cluster mode, all nodes must have the same port.

## Architecture

### Core Components

1. **Config module** (`config/`)
   - Responsible for loading configuration from environment variables
   - Supports `.env` files
   - Uses Viper for configuration management

2. **Cache module** (`cache/`)
   - Provides a unified cache interface
   - Supports automatic switching between single-node and cluster modes
   - Encapsulates the go-redis client

3. **Proxy module** (`proxy/`)
   - Implements RESP protocol parsing
   - Handles client connections
   - Command routing and execution

4. **Metrics & Health module** (`metrics/`)
   - Isolated Prometheus registry serving minimal connection pool gauges
   - HTTP server running on `:9121` with `/health` and `/metrics`

### Workflow

```
Client -> TCP connection -> RESP protocol parsing -> Command handling -> Redis execution -> Response formatting -> Client
```

## Dependencies

- `github.com/redis/go-redis/v9` - Redis client
- `github.com/rs/zerolog` - Structured JSON logging
- `github.com/prometheus/client_golang` - Prometheus metrics exporter
- `github.com/spf13/viper` - Configuration management
- `github.com/joho/godotenv` - Environment variable loading
- `github.com/jinzhu/copier` - Struct copying

## License

[MIT License](LICENSE)
