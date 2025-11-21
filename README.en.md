# Redis Proxy

A Redis proxy server implemented in Go, supporting single-node and cluster modes, and implementing the RESP protocol.

## Project Introduction

Redis Proxy is a lightweight Redis proxy service that can act as an intermediary between clients and a Redis server. It supports:

- ✅ Redis single-node mode
- ✅ Redis cluster mode
- ✅ RESP protocol parsing
- ✅ Support for common Redis commands
- ✅ Docker containerized deployment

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

Create a `.env` file in the project root:

```env
# Redis single-node configuration
REDIS_HOST=127.0.0.1
REDIS_PORT=6379
REDIS_PASSWORD=your_password
REDIS_DB=0

# Redis cluster configuration (multiple nodes separated by commas)
# REDIS_HOST=192.168.1.1,192.168.1.2,192.168.1.3
# REDIS_PORT=6379,6379,6379
```

### Running

#### Local Run

```bash
go run main.go
```

The service will start on port `16379`.

#### Using Docker

##### Pull image from Docker Hub

```bash
# Pull the latest version
docker pull hitosea/redis-proxy:latest

# Run the container
docker run -d \
  -p 16379:16379 \
  -e REDIS_HOST=your_redis_host \
  -e REDIS_PORT=6379 \
  -e REDIS_PASSWORD=your_password \
  -e REDIS_DB=0 \
  --name redis-proxy \
  hitosea/redis-proxy:latest
```

##### Build image locally

```bash
# Build the image
docker build -t redis-proxy .

# Run the container
docker run -d \
  -p 16379:16379 \
  -e REDIS_HOST=your_redis_host \
  -e REDIS_PORT=6379 \
  -e REDIS_PASSWORD=your_password \
  -e REDIS_DB=0 \
  --name redis-proxy \
  redis-proxy
```

#### Multi-platform build and publish

See the [Docker Build Guide](DOCKER_BUILD.md) for how to build multi-platform images and publish them to Docker Hub.

```bash
# Quick start
source .env.docker.local
./docker-build.sh --push --version v1.0.0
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

### Workflow

```
Client -> TCP connection -> RESP protocol parsing -> Command handling -> Redis execution -> Response formatting -> Client
```

## Dependencies

- `github.com/redis/go-redis/v9` - Redis client
- `github.com/spf13/viper` - Configuration management
- `github.com/joho/godotenv` - Environment variable loading
- `github.com/jinzhu/copier` - Struct copying
- `go.uber.org/zap` - Logging library

## Development Guide

### Adding a new command

1. In `proxy/redis.go`, add a new case to the `handleCommand` method:

```go
case "NEWCOMMAND":
    if len(cmd) < 2 {
        return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
    }
    if s.client != nil {
        result, err = s.client.NewCommand(ctx, cmd[1]).Result()
    } else {
        result, err = s.clusterClient.NewCommand(ctx, cmd[1]).Result()
    }
```

2. Ensure that single-node and cluster modes are handled correctly.

### Debugging

Enable detailed logging:

```go
// In main.go, configure the zap logger
logger, _ := zap.NewDevelopment()
def logger.Sync()
```

## Performance Optimization

- Use a connection pool to manage Redis connections
- Support concurrent handling of multiple client connections
- Efficient RESP protocol parsing
- Cluster mode supports read-write splitting

## Notes

1. **Cluster mode limitation**: In cluster mode, all nodes must have the same port.
2. **Database selection**: Cluster mode does not support multiple databases, the DB parameter will be ignored.
3. **Authentication**: The AUTH command always returns OK, the actual authentication is handled by the backend Redis.
4. **Command support**: Not all Redis commands are implemented, please refer to the list of supported commands.

## Troubleshooting

### Connection failed

```
Error creating Redis proxy: Unable to connect to Redis
```

**Solution**:
- Check if the Redis service is running
- Verify `REDIS_HOST` and `REDIS_PORT` configuration
- Check network connection and firewall settings

### Cluster connection failed

```
Error creating Redis proxy: Unable to connect to Redis cluster
```

**Solution**:
- Confirm that all cluster nodes are accessible
- Verify that the cluster configuration is correct
- Check the cluster status: `redis-cli --cluster check`

### Command not supported

```
ERR unknown command 'XXXX'
```

**Solution**:
- Refer to the list of supported commands
- Consider adding support for the new command

## Contribution Guide

Issues and Pull Requests are welcome!

1. Fork the project
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

[MIT License](LICENSE)

## Contact

If you have any questions or suggestions, please submit an issue.

## Changelog

### v1.0.0
- Initial release
- Support for basic Redis commands
- Support for single-node and cluster modes
- Docker support
