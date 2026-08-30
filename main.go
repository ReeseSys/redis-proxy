package main

import (
	"log"
	"redis-proxy/cache"
	"redis-proxy/config"
	"redis-proxy/logger"
	"redis-proxy/metrics"
	"redis-proxy/proxy"

	zlog "github.com/rs/zerolog/log"
)

// @BasePath /api/v1
func main() {
	// 初始化配置
	// Initialize config
	if err := config.Init(); err != nil {
		log.Fatalf("Failed to initialize config: %v", err)
	}

	// 初始化 Zerolog 日志
	// Initialize Zerolog logger
	logger.Init(config.App.LogLevel)

	// 初始化redis
	// Initialize redis
	cache.Init(cache.Redis, cache.Config{
		Host:               config.Redis.Host,
		Port:               config.Redis.Port,
		Password:           config.Redis.Password,
		DB:                 config.Redis.DB,
		PoolSize:           config.Redis.PoolSize,
		MinIdleConns:       config.Redis.MinIdleConns,
		PoolTimeout:        config.Redis.PoolTimeout,
		DialTimeout:        config.Redis.DialTimeout,
		ReadTimeout:        config.Redis.ReadTimeout,
		WriteTimeout:       config.Redis.WriteTimeout,
		ConnMaxIdleTime:    config.Redis.ConnMaxIdleTime,
		ConnMaxLifetime:    config.Redis.ConnMaxLifetime,
		StreamPoolSize:     config.Redis.StreamPoolSize,
		StreamMinIdleConns: config.Redis.StreamMinIdleConns,
	})

	// 启动 HTTP 监控 (Prometheus /metrics & /health)
	// Start HTTP server for Prometheus /metrics & /health
	metrics.StartHTTPServer(config.Metrics.Port)

	// 启动连接池统计信息定时日志
	// Start connection pool stats logger
	if config.App.EnablePoolLog {
		metrics.StartPoolStatsLogger(config.App.PoolLogInterval)
	}

	// 启动连接池自动恢复看门狗
	// Start auto-recovery watchdog for connection pool deadlock detection
	if config.AutoRecovery.Enable {
		metrics.StartWatchdog(config.AutoRecovery.CheckInterval, config.AutoRecovery.MaxFailures, config.Redis.PoolSize)
	}

	// 创建并启动服务器
	// Create and start the server
	server, err := proxy.NewServer(":16379")
	if err != nil {
		zlog.Error().Err(err).Msg("Error creating Redis proxy")
		return
	}

	zlog.Info().
		Str("backend_host", config.Redis.Host).
		Str("backend_port", config.Redis.Port).
		Msg("Redis proxy starting on port 16379...")

	if err := server.Start(); err != nil {
		zlog.Error().Err(err).Msg("Error starting Redis proxy")
		return
	}
}
