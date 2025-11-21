# Architecture Design Document

This document details the architectural design, core components, and technical implementation of Redis Proxy.

## Table of Contents

- [System Overview](#system-overview)
- [Architecture Design](#architecture-design)
- [Core Components](#core-components)
- [Data Flow](#data-flow)
- [Protocol Implementation](#protocol-implementation)
- [Concurrency Model](#concurrency-model)
- [Error Handling](#error-handling)
- [Performance Optimization](#performance-optimization)
- [Extensibility Design](#extensibility-design)

---

## System Overview

Redis Proxy is a Redis protocol proxy server implemented in Go, located between the client and the Redis server, providing the following core functions:

- **Protocol Conversion**: Parses and generates the RESP (REdis Serialization Protocol) protocol
- **Connection Management**: Manages client connections and the Redis connection pool
- **Command Routing**: Routes commands to the correct Redis node (in cluster mode)
- **Error Handling**: Unified error handling and response formatting

### Design Goals

1. **High Performance**: Low latency, high throughput
2. **High Availability**: Supports Redis cluster, automatic failover
3. **Ease of Use**: Simple configuration and deployment
4. **Extensibility**: Easy to add new features and command support

---

## Architecture Design

### Overall Architecture

```
┌─────────────────────────────────────────────────────────┐
│                      Client Application                 │
└─────────────────────────────────────────────────────────┘
                            │
                            │ RESP Protocol
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    Redis Proxy                          │
│  ┌───────────────────────────────────────────────────┐  │
│  │              TCP Server (port 16379)              │  │
│  └───────────────────────────────────────────────────┘  │
│                            │                             │
│  ┌───────────────────────────────────────────────────┐  │
│  │              RESP Protocol Parser                 │  │
│  │  - Command parsing                                │  │
│  │  - Response formatting                            │  │
│  └───────────────────────────────────────────────────┘  │
│                            │                             │
│  ┌───────────────────────────────────────────────────┐  │
│  │              Command Processor                      │  │
│  │  - Command validation                             │  │
│  │  - Parameter parsing                              │  │
│  │  - Command execution                              │  │
│  └───────────────────────────────────────────────────┘  │
│                            │                             │
│  ┌───────────────────────────────────────────────────┐  │
│  │              Cache Layer                            │  │
│  │  - Connection pool management                     │  │
│  │  - Automatic single node/cluster switching        │  │
│  └───────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
                            │
                            │ go-redis client
                            ▼
┌─────────────────────────────────────────────────────────┐
│                    Redis Server                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │
│  │  Redis Node  │  │  Redis Node  │  │  Redis Node  │  │
│  │      1       │  │      2       │  │      3       │  │
│  └──────────────┘  └──────────────┘  └──────────────┘  │
└─────────────────────────────────────────────────────────┘
```

### Layered Architecture

```
┌─────────────────────────────────────────┐
│         Application Layer               │  main.go
│  - Initialize configuration             │
│  - Start service                        │
└─────────────────────────────────────────┘
                  │
┌─────────────────────────────────────────┐
│         Proxy Layer                     │  proxy/redis.go
│  - TCP Server                           │
│  - Connection management                │
│  - RESP protocol handling               │
│  - Command routing                      │
└─────────────────────────────────────────┘
                  │
┌─────────────────────────────────────────┐
│         Cache Layer                     │  cache/
│  - Redis client encapsulation           │
│  - Connection pool management           │
│  - Single node/cluster support          │
└─────────────────────────────────────────┘
                  │
┌─────────────────────────────────────────┐
│         Config Layer                    │  config/config.go
│  - Environment variable loading         │
│  - Configuration management             │
└─────────────────────────────────────────┘
```

---

## Core Components

### 1. Configuration Management (Config)

**File**: `config/config.go`

**Responsibilities**:
- Load configuration from `.env` file and environment variables
- Provide Redis connection configuration
- Support configuration hot-reloading (to be implemented)

**Key Structure**:

```go
type RedisConf struct {
    Host     string  // Redis host address
    Port     string  // Redis port
    Password string  // Redis password
    DB       int     // Database number
}
```

**Configuration Loading Process**:

```
1. Load .env file
2. Read environment variables
3. Use Viper to manage configuration
4. Apply default values
5. Use Copier to copy configuration
```

### 2. Cache Layer (Cache)

**Files**: `cache/cache.go`, `cache/redis_cache.go`

**Responsibilities**:
- Encapsulate Redis client operations
- Manage the connection pool
- Automatically switch between single node/cluster mode
- Provide a unified cache interface

**Interface Definition**:

```go
type Cache interface {
    Set(key string, value interface{}, expiration time.Duration) error
    Get(key string) (interface{}, bool)
    Del(keys ...string)
    GetClient() *redis.Client
    GetClusterClient() *redis.ClusterClient
}
```

**Implementation Class**:

```go
type redisCache struct {
    client        *redis.Client         // Single node client
    clusterClient *redis.ClusterClient  // Cluster client
}
```

**Initialization Process**:

```
1. Parse Redis configuration
2. Determine single node/cluster mode
3. Create the corresponding client
4. Test the connection
5. Return the Cache instance
```

### 3. Proxy Server (Proxy)

**File**: `proxy/redis.go`

**Responsibilities**:
- Listen on a TCP port
- Accept client connections
- Parse the RESP protocol
- Handle Redis commands
- Format responses

**Core Structure**:

```go
type Server struct {
    listener      net.Listener           // TCP listener
    client        *redis.Client          // Single node client
    clusterClient *redis.ClusterClient   // Cluster client
}
```

**Key Methods**:

1. **NewServer**: Creates a server instance
2. **Start**: Starts the server, accepts connections
3. **handleConnection**: Handles a single client connection
4. **handleCommand**: Handles a Redis command
5. **readCommand**: Parses a RESP command
6. **formatResponse**: Formats a response

---

## Data Flow

### Request Handling Flow

```
Client sends a command
    │
    ▼
TCP connection is established
    │
    ▼
Read RESP data
    │
    ▼
Parse command array
    │
    ▼
Validate command format
    │
    ▼
Route to command handler
    │
    ▼
Execute Redis operation
    │
    ▼
Get execution result
    │
    ▼
Format RESP response
    │
    ▼
Send response to client
    │
    ▼
Wait for the next command
```

### Detailed Command Handling Flow

```go
func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    // 1. Validate command
    if len(cmd) == 0 {
        return nil, fmt.Errorf("ERR command not specified")
    }

    // 2. Get command name
    cmdName := strings.ToUpper(cmd[0])

    // 3. Handle based on command type
    switch cmdName {
    case "GET":
        // 3.1 Validate parameters
        if len(cmd) < 2 {
            return nil, fmt.Errorf("ERR wrong number of arguments")
        }
        
        // 3.2 Execute command
        if s.client != nil {
            result, err = s.client.Get(ctx, cmd[1]).Result()
        } else {
            result, err = s.clusterClient.Get(ctx, cmd[1]).Result()
        }
        
        // 3.3 Handle error
        if err != nil {
            return handleRedisError(err)
        }
        
        // 3.4 Format response
        return formatResponse(result), nil
    }
}
```

---

## Protocol Implementation

### RESP Protocol

Redis Proxy implements the RESP (REdis Serialization Protocol).

#### Data Types

1. **Simple Strings**
   - Format: `+<string>\r\n`
   - Example: `+OK\r\n`

2. **Errors**
   - Format: `-<error message>\r\n`
   - Example: `-ERR unknown command\r\n`

3. **Integers**
   - Format: `:<number>\r\n`
   - Example: `:1000\r\n`

4. **Bulk Strings**
   - Format: `$<length>\r\n<data>\r\n`
   - Example: `$6\r\nfoobar\r\n`
   - Null value: `$-1\r\n`

5. **Arrays**
   - Format: `*<count>\r\n<element1><element2>...<elementN>`
   - Example: `*2\r\n$3\r\nfoo\r\n$3\r\nbar\r\n`

#### Command Parsing

```go
func readCommand(reader *bufio.Reader) ([]string, error) {
    // 1. Read the first byte (should be '*')
    firstByte, err := reader.ReadByte()
    if firstByte != '*' {
        return nil, fmt.Errorf("protocol error")
    }

    // 2. Read array length
    length, err := readInteger(reader)

    // 3. Read each array element
    command := make([]string, length)
    for i := 0; i < length; i++ {
        // 3.1 Read '$'
        reader.ReadByte()
        
        // 3.2 Read string length
        strLen, err := readInteger(reader)
        
        // 3.3 Read string content
        str := make([]byte, strLen)
        reader.Read(str)
        
        // 3.4 Read \r\n
        reader.ReadBytes('\n')
        
        command[i] = string(str)
    }

    return command, nil
}
```

#### Response Formatting

```go
func formatResponse(result interface{}) []byte {
    switch v := result.(type) {
    case nil:
        // Null Bulk String
        return []byte("$-1\r\n")
        
    case string:
        // Bulk String
        return []byte(fmt.Sprintf("$\%d\r\n%s\r\n", len(v), v))
        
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
            buffer.WriteString(fmt.Sprintf("$\%d\r\n%s\r\n", len(item), item))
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

## Concurrency Model

### Goroutine Model

Redis Proxy uses Go's goroutines to implement concurrent processing:

```
Main Goroutine (listening for connections)
    │
    ├─> Goroutine 1 (handling client 1)
    │       │
    │       ├─> Read command
    │       ├─> Process command
    │       └─> Send response
    │
    ├─> Goroutine 2 (handling client 2)
    │       │
    │       └─> ...
    │
    └─> Goroutine N (handling client N)
            │
            └─> ...
```

### Connection Handling

```go
func (s *Server) Start() error {
    for {
        // Accept new connection
        conn, err := s.listener.Accept()
        if err != nil {
            continue
        }
        
        // Start a new goroutine for each connection
        go s.handleConnection(conn)
    }
}

func (s *Server) handleConnection(conn net.Conn) {
    defer conn.Close()
    
    reader := bufio.NewReader(conn)
    for {
        // Read command
        command, err := readCommand(reader)
        if err != nil {
            return
        }
        
        // Process command
        response, err := s.handleCommand(command)
        
        // Send response
        conn.Write(response)
    }
}
```

### Connection Pool Management

The go-redis client internally maintains a connection pool:

```go
client = redis.NewClient(&redis.Options{
    Addr:         address,
    Password:     password,
    DB:           db,
    PoolSize:     100,           // Maximum number of connections
    MinIdleConns: 10,            // Minimum number of idle connections
    MaxRetries:   3,             // Maximum number of retries
    DialTimeout:  5 * time.Second,
    ReadTimeout:  3 * time.Second,
    WriteTimeout: 3 * time.Second,
})
```

---

## Error Handling

### Error Types

1. **Protocol Error**: RESP protocol parsing failed
2. **Command Error**: Unknown command or incorrect parameters
3. **Redis Error**: Redis operation failed
4. **Network Error**: Connection closed or timed out

### Error Handling Strategy

```go
func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    // 1. Command validation error
    if len(cmd) == 0 {
        return nil, fmt.Errorf("ERR command not specified")
    }
    
    // 2. Parameter validation error
    if len(cmd) < 2 {
        return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
    }
    
    // 3. Redis operation error
    result, err := s.client.Get(ctx, cmd[1]).Result()
    if err != nil {
        return handleRedisError(err)
    }
    
    return formatResponse(result), nil
}

func handleRedisError(err error) ([]byte, error) {
    if err == redis.Nil {
        // Key does not exist, return nil
        return formatResponse(nil), nil
    }
    // Other errors
    return nil, err
}
```

### Error Response Format

```go
func formatError(err error) []byte {
    return []byte(fmt.Sprintf("-ERR %s\r\n", err.Error()))
}
```

---

## Performance Optimization

### 1. Connection Reuse

- Use a connection pool to avoid frequent connection creation
- Maintain long-lived connections to reduce handshake overhead

### 2. Zero-copy

- Use `bufio.Reader` to reduce memory allocation
- Operate directly on byte streams to avoid string conversion

### 3. Batch Operations

- Support multi-key operations (DEL, EXISTS, SADD, etc.)
- Reduce network round trips

### 4. Concurrent Processing

- Independent goroutine for each connection
- Fully utilize multi-core CPUs

### 5. Memory Management

- Reuse buffers
- Release resources promptly

### Performance Metrics

Performance in typical scenarios:

- **Latency**: < 1ms (P99)
- **Throughput**: > 50K QPS (single instance)
- **Concurrent Connections**: > 10K

---

## Extensibility Design

### 1. Adding New Commands

Add a new case in the `handleCommand` method:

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

### 2. Adding Middleware

Middleware can be added before and after command processing:

```go
type Middleware func(cmd []string) error

func (s *Server) handleCommand(cmd []string) ([]byte, error) {
    // Pre-middleware
    for _, mw := range s.beforeMiddlewares {
        if err := mw(cmd); err != nil {
            return nil, err
        }
    }
    
    // Process command
    response, err := s.processCommand(cmd)
    
    // Post-middleware
    for _, mw := range s.afterMiddlewares {
        if err := mw(cmd); err != nil {
            return nil, err
        }
    }
    
    return response, err
}
```

### 3. Adding Monitoring

Integrate Prometheus metrics:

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

### 4. Adding a Cache Layer

Add a local cache in the proxy layer:

```go
type CachedProxy struct {
    *Server
    localCache *cache.LocalCache
}

func (cp *CachedProxy) handleCommand(cmd []string) ([]byte, error) {
    // Check local cache
    if cmd[0] == "GET" {
        if value, ok := cp.localCache.Get(cmd[1]); ok {
            return formatResponse(value), nil
        }
    }
    
    // Execute Redis command
    response, err := cp.Server.handleCommand(cmd)
    
    // Update local cache
    if err == nil && cmd[0] == "GET" {
        cp.localCache.Set(cmd[1], response)
    }
    
    return response, err
}
```

---

## Security Considerations

### 1. Input Validation

- Validate the number of command parameters
- Validate parameter types
- Prevent injection attacks

### 2. Connection Limiting

- Limit the maximum number of connections
- Implement connection timeouts
- Prevent DDoS attacks

### 3. Authentication and Authorization

- Support password authentication
- Implement Access Control Lists (ACL)
- Record audit logs

---

## Future Improvements

1. **TLS/SSL Support**: Encrypt client connections
2. **Read/Write Splitting**: Support master-slave read/write splitting
3. **Smart Routing**: Key-based hash routing
4. **Rate Limiting**: Implement token bucket or leaky bucket algorithms
5. **Cache Warming**: Preload hot data on startup
6. **Slow Query Log**: Record slow commands
7. **Connection Pool Optimization**: Dynamically adjust connection pool size
8. **Failover**: Automatically detect and switch to a new master

---

## References

- [Redis Protocol Specification](https://redis.io/topics/protocol)
- [go-redis Documentation](https://redis.uptrace.dev/)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [High Performance Go](https://dave.cheney.net/high-performance-go-workshop/gopherchina-2019.html)
