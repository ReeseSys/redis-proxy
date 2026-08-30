package proxy

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"net"
	"redis-proxy/cache"
	"redis-proxy/config"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

type Server struct {
	listener            net.Listener
	client              *redis.Client
	clusterClient       *redis.ClusterClient
	streamClient        *redis.Client
	streamClusterClient *redis.ClusterClient
}

// connectionState tracks the state of a client connection
// connectionState 跟踪客户端连接的状态
type connectionState struct {
	inTransaction bool       // Whether in a MULTI transaction
	queuedCmds    [][]string // Queued commands in transaction
	watchedKeys   []string   // Keys being watched
}

func NewServer(listenAddr string) (*Server, error) {
	// 创建Redis集群客户端
	// Create Redis cluster client
	var client *redis.Client
	var clusterClient *redis.ClusterClient
	var streamClient *redis.Client
	var streamClusterClient *redis.ClusterClient

	hostList := strings.Split(config.Redis.Host, ",")
	if len(hostList) > 1 {
		clusterClient = cache.Global.GetClusterClient()
		streamClusterClient = cache.Global.GetStreamClusterClient()
	} else {
		client = cache.Global.GetClient()
		streamClient = cache.Global.GetStreamClient()
	}
	if client == nil && clusterClient == nil {
		return nil, fmt.Errorf("无法获取Redis客户端")
	}

	// 测试集群连接
	// Test cluster connection
	ctx := context.Background()
	if clusterClient != nil {
		if err := clusterClient.Ping(ctx).Err(); err != nil {
			return nil, fmt.Errorf("无法连接到Redis集群: %v", err)
		}
	} else {
		if err := client.Ping(ctx).Err(); err != nil {
			return nil, fmt.Errorf("无法连接到Redis: %v", err)
		}
	}

	// 创建TCP监听器
	// Create TCP listener
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, fmt.Errorf("无法监听端口 %s: %v", listenAddr, err)
	}

	return &Server{
		listener:            listener,
		client:              client,
		clusterClient:       clusterClient,
		streamClient:        streamClient,
		streamClusterClient: streamClusterClient,
	}, nil
}

func (s *Server) Start() error {
	if s == nil || s.listener == nil {
		return fmt.Errorf("服务器未正确初始化")
	}

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			log.Error().Err(err).Msg("failed to accept connection")
			continue
		}
		go s.handleConnection(conn)
	}
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	clientIP := conn.RemoteAddr().String()
	reader := bufio.NewReader(conn)
	// Initialize connection state for transaction support
	// 初始化连接状态以支持事务
	state := &connectionState{
		inTransaction: false,
		queuedCmds:    nil,
		watchedKeys:   nil,
	}

	for {
		// 读取RESP协议命令
		// Read RESP protocol command
		command, err := readCommand(reader)
		if err != nil {
			return
		}

		cmdName := "UNKNOWN"
		if len(command) > 0 {
			cmdName = strings.ToUpper(command[0])
		}

		startTime := time.Now()

		// 处理命令
		// Handle command
		response, err := s.handleCommand(ctx, command, state)
		duration := time.Since(startTime)
		durationMs := duration.Milliseconds()

		if err != nil {
			log.Error().
				Err(err).
				Str("cmd", cmdName).
				Str("client_ip", clientIP).
				Int64("duration_ms", durationMs).
				Msg("command execution failed")
			response = formatError(err)
		} else if durationMs >= config.App.SlowCmdMs && !isBlockingCmd(cmdName) {
			log.Warn().
				Str("cmd", cmdName).
				Str("client_ip", clientIP).
				Int64("duration_ms", durationMs).
				Msg("slow command execution")
		}

		// 发送响应
		// Send response
		if _, err := conn.Write(response); err != nil {
			return
		}
	}
}

// executeTransaction executes all queued commands in a transaction
// executeTransaction 在事务中执行所有排队的命令
func (s *Server) executeTransaction(ctx context.Context, state *connectionState) ([]byte, error) {
	// Reset transaction state
	// 重置事务状态
	state.inTransaction = false
	queuedCmds := state.queuedCmds
	state.queuedCmds = nil

	// If no commands queued, return empty array
	// 如果没有排队的命令，返回空数组
	if len(queuedCmds) == 0 {
		return []byte("*0\r\n"), nil
	}

	// Use Redis pipeline to execute commands as a transaction
	// 使用Redis管道将命令作为事务执行
	var results []interface{}
	var pipeErr error

	if s.client != nil {
		pipe := s.client.TxPipeline()

		// Queue all commands in the pipeline
		// 在管道中排队所有命令
		cmders := make([]redis.Cmder, len(queuedCmds))
		for i, cmd := range queuedCmds {
			args := make([]interface{}, len(cmd))
			for j, arg := range cmd {
				args[j] = arg
			}
			cmders[i] = pipe.Do(ctx, args...)
		}

		// Execute the pipeline
		// 执行管道
		_, pipeErr = pipe.Exec(ctx)

		// Collect results
		// 收集结果
		results = make([]interface{}, len(cmders))
		for i, cmder := range cmders {
			if pipeErr != nil && cmder.Err() != nil && cmder.Err() != redis.Nil {
				results[i] = cmder.Err()
			} else {
				val, err := cmder.(*redis.Cmd).Result()
				if err != nil && err != redis.Nil {
					results[i] = err
				} else {
					results[i] = val
				}
			}
		}
	} else {
		pipe := s.clusterClient.TxPipeline()

		// Queue all commands in the pipeline
		// 在管道中排队所有命令
		cmders := make([]redis.Cmder, len(queuedCmds))
		for i, cmd := range queuedCmds {
			args := make([]interface{}, len(cmd))
			for j, arg := range cmd {
				args[j] = arg
			}
			cmders[i] = pipe.Do(ctx, args...)
		}

		// Execute the pipeline
		// 执行管道
		_, pipeErr = pipe.Exec(ctx)

		// Collect results
		// 收集结果
		results = make([]interface{}, len(cmders))
		for i, cmder := range cmders {
			if pipeErr != nil && cmder.Err() != nil && cmder.Err() != redis.Nil {
				results[i] = cmder.Err()
			} else {
				val, err := cmder.(*redis.Cmd).Result()
				if err != nil && err != redis.Nil {
					results[i] = err
				} else {
					results[i] = val
				}
			}
		}
	}

	// Format results as RESP array
	// 将结果格式化为RESP数组
	return formatResponse(results), nil
}

func (s *Server) handleCommand(ctx context.Context, cmd []string, state *connectionState) ([]byte, error) {
	if len(cmd) == 0 {
		return nil, fmt.Errorf("ERR 未指定命令")
	}

	var result interface{}
	var err error

	// 处理特殊错误的函数
	// Function to handle special errors
	handleRedisError := func(err error) ([]byte, error) {
		if err == redis.Nil {
			// 当键不存在时，返回 nil
			// When the key does not exist, return nil
			return formatResponse(nil), nil
		}
		return nil, err
	}

	// 统一使用大写命令进行处理
	// Unify to use uppercase commands for processing
	cmdName := strings.ToUpper(cmd[0])

	// Handle transaction commands first
	// 首先处理事务命令
	switch cmdName {
	case "MULTI":
		if state.inTransaction {
			return nil, fmt.Errorf("ERR MULTI calls can not be nested")
		}
		state.inTransaction = true
		state.queuedCmds = make([][]string, 0)
		return []byte("+OK\r\n"), nil

	case "EXEC":
		if !state.inTransaction {
			return nil, fmt.Errorf("ERR EXEC without MULTI")
		}
		// Execute all queued commands
		// 执行所有排队的命令
		return s.executeTransaction(ctx, state)

	case "DISCARD":
		if !state.inTransaction {
			return nil, fmt.Errorf("ERR DISCARD without MULTI")
		}
		state.inTransaction = false
		state.queuedCmds = nil
		return []byte("+OK\r\n"), nil

	case "WATCH":
		if state.inTransaction {
			return nil, fmt.Errorf("ERR WATCH inside MULTI is not allowed")
		}
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'watch' command")
		}
		// Add keys to watch list (for state tracking only)
		// 将键添加到监视列表（仅用于状态跟踪）
		state.watchedKeys = append(state.watchedKeys, cmd[1:]...)
		// Just return OK without connecting to Redis
		// 只返回OK，不连接到Redis
		return []byte("+OK\r\n"), nil

	case "UNWATCH":
		// Clear watched keys (for state tracking only)
		// 清除监视的键（仅用于状态跟踪）
		state.watchedKeys = nil
		// Just return OK without connecting to Redis
		// 只返回OK，不连接到Redis
		return []byte("+OK\r\n"), nil
	}

	// If in transaction, queue the command instead of executing it
	// 如果在事务中，将命令排队而不是执行
	if state.inTransaction {
		state.queuedCmds = append(state.queuedCmds, cmd)
		return []byte("+QUEUED\r\n"), nil
	}

	// Normal command processing
	// 正常命令处理
	switch cmdName {
	case "PING":
		return []byte("+PONG\r\n"), nil

	case "AUTH":
		// 总是返回 OK，因为我们不需要实际的认证
		// Always return OK, because we don't need actual authentication
		return []byte("+OK\r\n"), nil

	case "QUIT":
		return []byte("+OK\r\n"), nil

	case "HELLO":
		// HELLO [protover [AUTH username password] [SETNAME clientname]]
		// Support Redis HELLO command for protocol negotiation
		protover := 2 // Default to RESP2
		if len(cmd) > 1 {
			if pv, err := strconv.Atoi(cmd[1]); err == nil && (pv == 2 || pv == 3) {
				protover = pv
			}
		}

		// Build response based on protocol version
		if protover == 3 {
			// RESP3 format (map type)
			resp := []interface{}{
				"server", "redis",
				"version", "6.0.0",
				"proto", int64(3),
				"id", int64(1),
				"mode", "standalone",
				"role", "master",
				"modules", []interface{}{},
			}
			result = resp
		} else {
			// RESP2 format (array)
			result = []interface{}{
				"server", "redis",
				"version", "6.0.0",
				"proto", int64(2),
				"id", int64(1),
				"mode", "standalone",
				"role", "master",
				"modules", []interface{}{},
			}
		}

	case "GET":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.Get(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.Get(ctx, cmd[1]).Result()
		}

	case "MGET":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.MGet(ctx, cmd[1:]...).Result()
		} else {
			result, err = s.clusterClient.MGet(ctx, cmd[1:]...).Result()
		}

	case "PSETEX":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 解析过期时间（毫秒）
		// Parse expiration time (milliseconds)
		milliseconds, parseErr := strconv.ParseInt(cmd[2], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not an integer or out of range")
		}
		if s.client != nil {
			result, err = s.client.Set(ctx, cmd[1], cmd[3], time.Duration(milliseconds)*time.Millisecond).Result()
		} else {
			result, err = s.clusterClient.Set(ctx, cmd[1], cmd[3], time.Duration(milliseconds)*time.Millisecond).Result()
		}

	case "SET":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.Set(ctx, cmd[1], cmd[2], 0).Result()
		} else {
			result, err = s.clusterClient.Set(ctx, cmd[1], cmd[2], 0).Result()
		}

	case "SETEX":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 解析过期时间（秒）
		// Parse expiration time (seconds)
		seconds, parseErr := strconv.ParseInt(cmd[2], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not an integer or out of range")
		}
		if s.client != nil {
			result, err = s.client.SetEx(ctx, cmd[1], cmd[3], time.Duration(seconds)*time.Second).Result()
		} else {
			result, err = s.clusterClient.SetEx(ctx, cmd[1], cmd[3], time.Duration(seconds)*time.Second).Result()
		}

	case "DEL":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.Del(ctx, cmd[1:len(cmd)]...).Result()
		} else {
			result, err = s.clusterClient.Del(ctx, cmd[1:len(cmd)]...).Result()
		}

	case "EXISTS":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.Exists(ctx, cmd[1:len(cmd)]...).Result()
		} else {
			result, err = s.clusterClient.Exists(ctx, cmd[1:len(cmd)]...).Result()
		}

	case "EXPIRE":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		seconds, parseErr := strconv.ParseInt(cmd[2], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not an integer or out of range")
		}
		if s.client != nil {
			result, err = s.client.Expire(ctx, cmd[1], time.Duration(seconds)*time.Second).Result()
		} else {
			result, err = s.clusterClient.Expire(ctx, cmd[1], time.Duration(seconds)*time.Second).Result()
		}

	case "PEXPIRE":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		milliseconds, parseErr := strconv.ParseInt(cmd[2], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not an integer or out of range")
		}
		if s.client != nil {
			result, err = s.client.PExpire(ctx, cmd[1], time.Duration(milliseconds)*time.Millisecond).Result()
		} else {
			result, err = s.clusterClient.PExpire(ctx, cmd[1], time.Duration(milliseconds)*time.Millisecond).Result()
		}

	case "INCR":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.Incr(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.Incr(ctx, cmd[1]).Result()
		}

	case "DECR":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.Decr(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.Decr(ctx, cmd[1]).Result()
		}

	case "HGET":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.HGet(ctx, cmd[1], cmd[2]).Result()
		} else {
			result, err = s.clusterClient.HGet(ctx, cmd[1], cmd[2]).Result()
		}

	case "HSET":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.HSet(ctx, cmd[1], cmd[2], cmd[3]).Result()
		} else {
			result, err = s.clusterClient.HSet(ctx, cmd[1], cmd[2], cmd[3]).Result()
		}

	case "HDEL":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.HDel(ctx, cmd[1], cmd[2:len(cmd)]...).Result()
		} else {
			result, err = s.clusterClient.HDel(ctx, cmd[1], cmd[2:len(cmd)]...).Result()
		}

	case "HINCRBYFLOAT":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		increment, parseErr := strconv.ParseFloat(cmd[3], 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not a valid float")
		}
		if s.client != nil {
			result, err = s.client.HIncrByFloat(ctx, cmd[1], cmd[2], increment).Result()
		} else {
			result, err = s.clusterClient.HIncrByFloat(ctx, cmd[1], cmd[2], increment).Result()
		}

	case "HGETALL":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		var hmap map[string]string
		if s.client != nil {
			hmap, err = s.client.HGetAll(ctx, cmd[1]).Result()
		} else {
			hmap, err = s.clusterClient.HGetAll(ctx, cmd[1]).Result()
		}
		if err != nil {
			return nil, err
		}
		// 将 map[string]string 转换为 []string，其中包含交替的字段和值
		// Convert map[string]string to []string containing alternating fields and values
		list := make([]string, 0, len(hmap)*2)
		for k, v := range hmap {
			list = append(list, k, v)
		}
		result = list

	case "HKEYS":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.HKeys(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.HKeys(ctx, cmd[1]).Result()
		}

	case "HVALS":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.HVals(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.HVals(ctx, cmd[1]).Result()
		}

	case "LPUSH":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 将[]string转换为[]interface{}
		// Convert []string to []interface{}
		members := make([]interface{}, len(cmd)-2)
		for i, v := range cmd[2:] {
			members[i] = v
		}
		if s.client != nil {
			result, err = s.client.LPush(ctx, cmd[1], members...).Result()
		} else {
			result, err = s.clusterClient.LPush(ctx, cmd[1], members...).Result()
		}

	case "RPUSH":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 将[]string转换为[]interface{}
		// Convert []string to []interface{}
		members := make([]interface{}, len(cmd)-2)
		for i, v := range cmd[2:] {
			members[i] = v
		}
		if s.client != nil {
			result, err = s.client.RPush(ctx, cmd[1], members...).Result()
		} else {
			result, err = s.clusterClient.RPush(ctx, cmd[1], members...).Result()
		}

	case "LPOP":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.LPop(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.LPop(ctx, cmd[1]).Result()
		}

	case "RPOP":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.RPop(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.RPop(ctx, cmd[1]).Result()
		}

	case "SADD":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 将[]string转换为[]interface{}
		// Convert []string to []interface{}
		members := make([]interface{}, len(cmd)-2)
		for i, v := range cmd[2:] {
			members[i] = v
		}
		if s.client != nil {
			result, err = s.client.SAdd(ctx, cmd[1], members...).Result()
		} else {
			result, err = s.clusterClient.SAdd(ctx, cmd[1], members...).Result()
		}

	case "SREM":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 将[]string转换为[]interface{}
		// Convert []string to []interface{}
		members := make([]interface{}, len(cmd)-2)
		for i, v := range cmd[2:] {
			members[i] = v
		}
		if s.client != nil {
			result, err = s.client.SRem(ctx, cmd[1], members...).Result()
		} else {
			result, err = s.clusterClient.SRem(ctx, cmd[1], members...).Result()
		}

	case "SMEMBERS":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		if s.client != nil {
			result, err = s.client.SMembers(ctx, cmd[1]).Result()
		} else {
			result, err = s.clusterClient.SMembers(ctx, cmd[1]).Result()
		}

	case "ZADD":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		score, parseErr := strconv.ParseFloat(cmd[2], 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not a valid float")
		}
		if s.client != nil {
			result, err = s.client.ZAdd(ctx, cmd[1], redis.Z{Score: score, Member: cmd[3]}).Result()
		} else {
			result, err = s.clusterClient.ZAdd(ctx, cmd[1], redis.Z{Score: score, Member: cmd[3]}).Result()
		}

	case "ZREM", "zrem":
		if len(cmd) < 3 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		// 将[]string转换为[]interface{}
		// Convert []string to []interface{}
		members := make([]interface{}, len(cmd)-2)
		for i, v := range cmd[2:] {
			members[i] = v
		}
		if s.client != nil {
			result, err = s.client.ZRem(ctx, cmd[1], members...).Result()
		} else {
			result, err = s.clusterClient.ZRem(ctx, cmd[1], members...).Result()
		}

	case "ZRANGE":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for '%s' command", cmd[0])
		}
		start, parseErr := strconv.ParseInt(cmd[2], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not an integer or out of range")
		}
		stop, parseErr := strconv.ParseInt(cmd[3], 10, 64)
		if parseErr != nil {
			return nil, fmt.Errorf("ERR value is not an integer or out of range")
		}
		if s.client != nil {
			result, err = s.client.ZRange(ctx, cmd[1], start, stop).Result()
		} else {
			result, err = s.clusterClient.ZRange(ctx, cmd[1], start, stop).Result()
		}

	case "XADD":
		if len(cmd) < 5 || len(cmd)%2 != 1 {
			if len(cmd) != 7 || strings.ToUpper(cmd[2]) != "MAXLEN" {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'xadd' command")
			}
		}

		args := &redis.XAddArgs{
			Stream: cmd[1],
		}

		var valuesOffset int
		if strings.ToUpper(cmd[2]) == "MAXLEN" {
			maxlen, err := strconv.ParseInt(cmd[3], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("ERR value is not an integer or out of range")
			}
			args.MaxLen = maxlen
			args.ID = cmd[4]
			valuesOffset = 5
		} else {
			args.ID = cmd[2]
			valuesOffset = 3
		}

		values := make(map[string]interface{})
		for i := valuesOffset; i < len(cmd); i += 2 {
			values[cmd[i]] = cmd[i+1]
		}
		args.Values = values

		if s.client != nil {
			result, err = s.client.XAdd(ctx, args).Result()
		} else {
			result, err = s.clusterClient.XAdd(ctx, args).Result()
		}

	case "XREAD":
		args := &redis.XReadArgs{}
		var streamsNext bool
		for i := 1; i < len(cmd); i++ {
			switch strings.ToUpper(cmd[i]) {
			case "COUNT":
				if i+1 >= len(cmd) {
					return nil, fmt.Errorf("ERR syntax error in XREAD command")
				}
				count, err := strconv.ParseInt(cmd[i+1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("ERR value is not an integer or out of range")
				}
				args.Count = count
				i++
			case "BLOCK":
				if i+1 >= len(cmd) {
					return nil, fmt.Errorf("ERR syntax error in XREAD command")
				}
				block, err := strconv.ParseInt(cmd[i+1], 10, 64)
				if err != nil {
					return nil, fmt.Errorf("ERR value is not an integer or out of range")
				}
				args.Block = time.Duration(block) * time.Millisecond
				i++
			case "STREAMS":
				streamsNext = true
			default:
				if streamsNext {
					args.Streams = append(args.Streams, cmd[i])
				}
			}
		}

		if len(args.Streams) == 0 || len(args.Streams)%2 != 0 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'xread' command")
		}

		if s.streamClient != nil {
			result, err = s.streamClient.XRead(ctx, args).Result()
		} else if s.streamClusterClient != nil {
			result, err = s.streamClusterClient.XRead(ctx, args).Result()
		} else if s.client != nil {
			result, err = s.client.XRead(ctx, args).Result()
		} else {
			result, err = s.clusterClient.XRead(ctx, args).Result()
		}
	case "XGROUP":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'xgroup' command")
		}
		subcommand := strings.ToUpper(cmd[1])
		switch subcommand {
		case "CREATE":
			if len(cmd) != 5 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'xgroup create' command")
			}
			key, group, start := cmd[2], cmd[3], cmd[4]
			if s.client != nil {
				result, err = s.client.XGroupCreate(ctx, key, group, start).Result()
			} else {
				result, err = s.clusterClient.XGroupCreate(ctx, key, group, start).Result()
			}
		case "SETID":
			if len(cmd) != 5 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'xgroup setid' command")
			}
			key, group, start := cmd[2], cmd[3], cmd[4]
			if s.client != nil {
				result, err = s.client.XGroupSetID(ctx, key, group, start).Result()
			} else {
				result, err = s.clusterClient.XGroupSetID(ctx, key, group, start).Result()
			}
		case "DESTROY":
			if len(cmd) != 4 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'xgroup destroy' command")
			}
			key, group := cmd[2], cmd[3]
			if s.client != nil {
				result, err = s.client.XGroupDestroy(ctx, key, group).Result()
			} else {
				result, err = s.clusterClient.XGroupDestroy(ctx, key, group).Result()
			}
		case "CREATECONSUMER":
			if len(cmd) != 5 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'xgroup createconsumer' command")
			}
			key, group, consumer := cmd[2], cmd[3], cmd[4]
			if s.client != nil {
				result, err = s.client.XGroupCreateConsumer(ctx, key, group, consumer).Result()
			} else {
				result, err = s.clusterClient.XGroupCreateConsumer(ctx, key, group, consumer).Result()
			}
		case "DELCONSUMER":
			if len(cmd) != 5 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'xgroup delconsumer' command")
			}
			key, group, consumer := cmd[2], cmd[3], cmd[4]
			if s.client != nil {
				result, err = s.client.XGroupDelConsumer(ctx, key, group, consumer).Result()
			} else {
				result, err = s.clusterClient.XGroupDelConsumer(ctx, key, group, consumer).Result()
			}
		default:
			return nil, fmt.Errorf("ERR unknown subcommand for XGROUP")
		}

	case "XREADGROUP":
		// Note: COUNT, BLOCK, and NOACK arguments are not supported yet.
		if len(cmd) < 6 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'xreadgroup' command")
		}
		groupCmdIndex := -1
		for i, token := range cmd {
			if strings.ToUpper(token) == "GROUP" {
				groupCmdIndex = i
				break
			}
		}

		if groupCmdIndex == -1 || groupCmdIndex+2 >= len(cmd) {
			return nil, fmt.Errorf("ERR syntax error in XREADGROUP command")
		}

		group := cmd[groupCmdIndex+1]
		consumer := cmd[groupCmdIndex+2]

		streamsCmdIndex := -1
		for i, token := range cmd {
			if strings.ToUpper(token) == "STREAMS" {
				streamsCmdIndex = i
				break
			}
		}

		if streamsCmdIndex == -1 {
			return nil, fmt.Errorf("ERR syntax error in XREADGROUP command")
		}

		streams := cmd[streamsCmdIndex+1:]
		if len(streams) == 0 || len(streams)%2 != 0 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'xreadgroup' command")
		}

		streamNames := streams[:len(streams)/2]
		streamIDs := streams[len(streams)/2:]

		streamsAndIDs := make([]string, len(streams))
		for i := 0; i < len(streamNames); i++ {
			streamsAndIDs[i] = streamNames[i]
			streamsAndIDs[i+len(streamNames)] = streamIDs[i]
		}

		if s.streamClient != nil {
			result, err = s.streamClient.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    group,
				Consumer: consumer,
				Streams:  streamsAndIDs,
			}).Result()
		} else if s.streamClusterClient != nil {
			result, err = s.streamClusterClient.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    group,
				Consumer: consumer,
				Streams:  streamsAndIDs,
			}).Result()
		} else if s.client != nil {
			result, err = s.client.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    group,
				Consumer: consumer,
				Streams:  streamsAndIDs,
			}).Result()
		} else {
			result, err = s.clusterClient.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    group,
				Consumer: consumer,
				Streams:  streamsAndIDs,
			}).Result()
		}

	case "XACK":
		if len(cmd) < 4 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'xack' command")
		}
		key, group := cmd[1], cmd[2]
		ids := cmd[3:]
		if s.client != nil {
			result, err = s.client.XAck(ctx, key, group, ids...).Result()
		} else {
			result, err = s.clusterClient.XAck(ctx, key, group, ids...).Result()
		}

	case "CLUSTER":
		if s.client != nil {
			result, err = s.client.ClusterInfo(ctx).Result()
		} else {
			result, err = s.clusterClient.ClusterInfo(ctx).Result()
		}

	case "INFO", "info":
		info := "# Server\r\n" +
			"redis_version:6.0.0\r\n" +
			"redis_mode:standalone\r\n" +
			"tcp_port:6739\r\n" +
			"# Clients\r\n" +
			"connected_clients:1\r\n" +
			"# Memory\r\n" +
			"used_memory_human:1.00M\r\n"
		result = info

	case "CLIENT":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'client' command")
		}
		subcommand := strings.ToUpper(cmd[1])
		switch subcommand {
		case "SETNAME":
			if len(cmd) != 3 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client setname' command")
			}
			// In a full implementation, would store client name
			// For now, just return OK
			result = "OK"
		case "GETNAME":
			if len(cmd) != 2 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client getname' command")
			}
			// Return nil if no name is set
			result = nil
		case "ID":
			if len(cmd) != 2 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client id' command")
			}
			// Return a client ID
			result = int64(1)
		case "LIST":
			if len(cmd) > 3 {
				return nil, fmt.Errorf("ERR syntax error")
			}
			// Return a simple client list
			// Format: id=1 addr=127.0.0.1:12345 name= age=0 idle=0 flags=N
			clientInfo := "id=1 addr=127.0.0.1:6379 name= age=0 idle=0 flags=N db=0 sub=0 psub=0 multi=-1 qbuf=0 qbuf-free=0 obl=0 oll=0 omem=0 events=r cmd=client"
			result = clientInfo
		case "KILL":
			if len(cmd) < 3 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client kill' command")
			}
			// Return OK - in a real implementation would kill the connection
			result = "OK"
		case "PAUSE":
			if len(cmd) < 3 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client pause' command")
			}
			// Return OK
			result = "OK"
		case "REPLY":
			if len(cmd) != 3 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client reply' command")
			}
			mode := strings.ToUpper(cmd[2])
			if mode != "ON" && mode != "OFF" && mode != "SKIP" {
				return nil, fmt.Errorf("ERR syntax error")
			}
			result = "OK"
		case "SETINFO":
			if len(cmd) != 4 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client setinfo' command")
			}
			// Redis 7.2+ command for setting client library name/version
			result = "OK"
		case "GETINFO":
			if len(cmd) != 2 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'client getinfo' command")
			}
			// Return client info as array
			result = []interface{}{}
		default:
			return nil, fmt.Errorf("ERR unknown subcommand '%s'. Try CLIENT HELP", cmd[1])
		}

	case "CONFIG", "config":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'config' command")
		}
		switch strings.ToLower(cmd[1]) {
		case "get":
			if len(cmd) < 3 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'config get' command")
			}
			// 返回一个空的配置列表
			// Return an empty config list
			result = []interface{}{}
		case "set":
			if len(cmd) < 4 {
				return nil, fmt.Errorf("ERR wrong number of arguments for 'config set' command")
			}
			// 假装设置成功
			// Pretend to set successfully
			result = "OK"
		default:
			return nil, fmt.Errorf("ERR unknown subcommand or wrong number of arguments for '%s'. Try CONFIG HELP", cmd[1])
		}

	case "DBSIZE":
		if s.client != nil {
			result, err = s.client.DBSize(ctx).Result()
		} else {
			result, err = s.clusterClient.DBSize(ctx).Result()
		}

	case "SCAN":
		var cursor uint64
		var scanErr error
		if len(cmd) > 1 {
			cursor, scanErr = strconv.ParseUint(cmd[1], 10, 64)
			if scanErr != nil {
				return nil, fmt.Errorf("ERR value is not an integer or out of range")
			}
		}

		var match string
		var count int64 = 10
		for i := 2; i < len(cmd); i += 2 {
			if i+1 >= len(cmd) {
				break
			}
			switch strings.ToLower(cmd[i]) {
			case "match":
				match = cmd[i+1]
			case "count":
				if c, err := strconv.ParseInt(cmd[i+1], 10, 64); err == nil {
					count = c
				}
			}
		}

		var keys []string
		var nextCursor uint64
		if s.client != nil {
			keys, nextCursor, err = s.client.Scan(ctx, cursor, match, count).Result()
			if err != nil {
				return nil, err
			}
		} else {
			keys, nextCursor, err = s.clusterClient.Scan(ctx, cursor, match, count).Result()
			if err != nil {
				return nil, err
			}
		}
		result = []interface{}{nextCursor, keys}

	case "MODULE":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'module' command")
		}
		switch strings.ToLower(cmd[1]) {
		case "list":
			// 返回空模块列表
			// Return empty module list
			result = []interface{}{}
		case "load":
			result = "OK"
		default:
			return nil, fmt.Errorf("ERR unknown subcommand or wrong number of arguments for 'module' command")
		}

	case "SELECT":
		if len(cmd) < 2 {
			return nil, fmt.Errorf("ERR wrong number of arguments for 'select' command")
		}
		// 检查数据库索引是否为数字
		// Check if the database index is a number
		db, err := strconv.Atoi(cmd[1])
		if err != nil {
			return nil, fmt.Errorf("ERR invalid DB index")
		}
		if db < 0 {
			return nil, fmt.Errorf("ERR DB index is out of range")
		}
		// 切换数据库
		// Switch database
		if s.client != nil {
			err = s.client.Do(ctx, "SELECT", db).Err()
		} else {
			err = s.clusterClient.Do(ctx, "SELECT", db).Err()
		}
		if err != nil {
			return nil, err
		}
		result = "OK"

	default:
		return nil, fmt.Errorf("ERR unknown command '%s'", cmd[0])
	}

	if err != nil {
		return handleRedisError(err)
	}

	return formatResponse(result), nil
}

func readCommand(reader *bufio.Reader) ([]string, error) {
	// 读取第一个字节
	// Read the first byte
	firstByte, err := reader.ReadByte()
	if err != nil {
		return nil, err
	}

	switch firstByte {
	case '*':
		// 读取数组长度
		// Read array length
		length, err := readInteger(reader)
		if err != nil {
			return nil, err
		}

		// 读取数组元素
		// Read array elements
		command := make([]string, length)
		for i := 0; i < length; i++ {
			// 读取 $
			// Read $
			if b, err := reader.ReadByte(); err != nil || b != '$' {
				return nil, fmt.Errorf("protocol error: expected '$', got '%c'", b)
			}

			// 读取字符串长度
			// Read string length
			strLen, err := readInteger(reader)
			if err != nil {
				return nil, err
			}

			// 读取字符串内容
			// Read string content
			str := make([]byte, strLen)

			// 使用ReadFull确保完整读取所有字节
			// Use ReadFull to ensure all bytes are read completely
			totalRead := 0
			for totalRead < strLen {
				n, err := reader.Read(str[totalRead:])
				if err != nil {
					return nil, err
				}
				totalRead += n
				if totalRead >= strLen {
					break
				}
			}

			// 读取 \r\n
			// Read \r\n
			if _, err := reader.ReadBytes('\n'); err != nil {
				return nil, err
			}

			command[i] = string(str)
		}
		return command, nil
	default:
		return nil, fmt.Errorf("protocol error: expected '*', got '%c'", firstByte)
	}
}

func readInteger(reader *bufio.Reader) (int, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimRight(line, "\r\n"))
}

func formatResponse(result interface{}) []byte {
	switch v := result.(type) {
	case nil:
		return []byte("$-1\r\n")
	case string:
		if v == "OK" {
			return []byte("+OK\r\n")
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))
	case error:
		return []byte(fmt.Sprintf("-ERR %s\r\n", v.Error()))
	case bool:
		// 布尔值转换为整数
		// Convert boolean to integer
		if v {
			return []byte(":1\r\n")
		}
		return []byte(":0\r\n")
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return []byte(fmt.Sprintf(":%v\r\n", v))
	case float32, float64:
		return []byte(fmt.Sprintf(":%v\r\n", v))
	case []string:
		// 处理字符串数组
		// Handle string array
		var buffer bytes.Buffer
		buffer.WriteString(fmt.Sprintf("*%d\r\n", len(v)))
		for _, item := range v {
			buffer.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(item), item))
		}
		return buffer.Bytes()
	case []interface{}:
		// 处理接口数组
		// Handle interface array
		var buffer bytes.Buffer
		buffer.WriteString(fmt.Sprintf("*%d\r\n", len(v)))
		for _, item := range v {
			itemBytes := formatResponse(item)
			buffer.Write(itemBytes)
		}
		return buffer.Bytes()
	case []redis.XStream:
		var buffer bytes.Buffer
		buffer.WriteString(fmt.Sprintf("*%d\r\n", len(v)))
		for _, stream := range v {
			buffer.WriteString(fmt.Sprintf("*2\r\n$%d\r\n%s\r\n", len(stream.Stream), stream.Stream))
			buffer.WriteString(fmt.Sprintf("*%d\r\n", len(stream.Messages)))
			for _, msg := range stream.Messages {
				buffer.WriteString(fmt.Sprintf("*2\r\n$%d\r\n%s\r\n", len(msg.ID), msg.ID))
				buffer.WriteString(fmt.Sprintf("*%d\r\n", len(msg.Values)*2))
				for key, val := range msg.Values {
					buffer.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(key), key))
					valStr := fmt.Sprintf("%v", val)
					buffer.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(valStr), valStr))
				}
			}
		}
		return buffer.Bytes()
	default:
		// 默认情况，尝试转换为字符串
		// Default case, try to convert to string
		return []byte(fmt.Sprintf("+%v\r\n", v))
	}
}

func formatError(err error) []byte {
	return []byte(fmt.Sprintf("-ERR %s\r\n", err.Error()))
}

func isBlockingCmd(cmd string) bool {
	switch cmd {
	case "XREAD", "XREADGROUP", "BLPOP", "BRPOP", "BRPOPLPUSH", "BLMOVE", "BZPOPMIN", "BZPOPMAX":
		return true
	default:
		return false
	}
}

