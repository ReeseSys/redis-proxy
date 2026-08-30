package config

import (
	"os"
	"time"

	"github.com/jinzhu/copier"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

var (
	Redis        RedisConf
	App          AppConf
	Metrics      MetricsConf
	AutoRecovery AutoRecoveryConf
)

type AppConf struct {
	LogLevel        string
	SlowCmdMs       int64
	EnablePoolLog   bool
	PoolLogInterval time.Duration
}

type AutoRecoveryConf struct {
	Enable        bool
	MaxFailures   int
	CheckInterval time.Duration
}

type MetricsConf struct {
	Enabled string
	Port    string
}

type RedisConf struct {
	Host     string
	Port     string
	Password string
	// 数据库(0~15)
	// Database (0-15)
	DB int

	// 连接池和超时配置
	// Connection pool and timeout configurations
	PoolSize           int
	MinIdleConns       int
	PoolTimeout        time.Duration
	DialTimeout        time.Duration
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	ConnMaxIdleTime    time.Duration
	ConnMaxLifetime    time.Duration
	StreamPoolSize     int
	StreamMinIdleConns int
}

func Init() error {
	// 加载 .env 文件 (如果不存在则忽略)
	// Load .env file (ignore if it does not exist)
	err := godotenv.Load("./.env")
	if err != nil && !os.IsNotExist(err) {
		// Log or ignore if file doesn't exist
	}

	// 加载环境变量到 viper
	// Load environment variables into viper
	viper.AutomaticEnv()

	opt := copier.Option{IgnoreEmpty: true}

	appConf()
	metricsConf()
	autoRecoveryConf()
	redisConf(opt) // Redis

	return nil
}

func appConf() {
	logLevel := viper.GetString("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}
	slowCmdMs := viper.GetInt64("LOG_SLOW_CMD_MS")
	if slowCmdMs <= 0 {
		slowCmdMs = 200
	}
	enablePoolLog := true
	if viper.IsSet("ENABLE_POOL_STATS_LOG") {
		enablePoolLog = viper.GetBool("ENABLE_POOL_STATS_LOG")
	}
	poolLogInterval := viper.GetDuration("POOL_STATS_LOG_INTERVAL")
	if poolLogInterval <= 0 {
		poolLogInterval = 30 * time.Second
	}

	App = AppConf{
		LogLevel:        logLevel,
		SlowCmdMs:       slowCmdMs,
		EnablePoolLog:   enablePoolLog,
		PoolLogInterval: poolLogInterval,
	}
}

func autoRecoveryConf() {
	enable := false
	if viper.IsSet("ENABLE_AUTO_RECOVERY") {
		enable = viper.GetBool("ENABLE_AUTO_RECOVERY")
	}
	maxFailures := viper.GetInt("AUTO_RECOVERY_MAX_FAILURES")
	if maxFailures <= 0 {
		maxFailures = 3
	}
	checkInterval := viper.GetDuration("AUTO_RECOVERY_CHECK_INTERVAL")
	if checkInterval <= 0 {
		checkInterval = 5 * time.Second
	}

	AutoRecovery = AutoRecoveryConf{
		Enable:        enable,
		MaxFailures:   maxFailures,
		CheckInterval: checkInterval,
	}
}

func metricsConf() {
	metricsPort := viper.GetString("METRICS_PORT")
	if metricsPort == "" {
		metricsPort = "9121"
	}
	Metrics = MetricsConf{
		Enabled: "true",
		Port:    metricsPort,
	}
}

func redisConf(opt copier.Option) {
	Redis = RedisConf{
		Host:               "127.0.0.1",
		Port:               "6379",
		Password:           "password",
		DB:                 0,
		PoolSize:           100,
		MinIdleConns:       10,
		PoolTimeout:        10 * time.Second,
		DialTimeout:        5 * time.Second,
		ReadTimeout:        3 * time.Second,
		WriteTimeout:       3 * time.Second,
		ConnMaxIdleTime:    5 * time.Minute,
		ConnMaxLifetime:    30 * time.Minute,
		StreamPoolSize:     50,
		StreamMinIdleConns: 5,
	}

	poolSize := viper.GetInt("REDIS_POOL_SIZE")
	minIdleConns := viper.GetInt("REDIS_MIN_IDLE_CONNS")
	poolTimeout := viper.GetDuration("REDIS_POOL_TIMEOUT")
	dialTimeout := viper.GetDuration("REDIS_DIAL_TIMEOUT")
	readTimeout := viper.GetDuration("REDIS_READ_TIMEOUT")
	writeTimeout := viper.GetDuration("REDIS_WRITE_TIMEOUT")
	connMaxIdleTime := viper.GetDuration("REDIS_CONN_MAX_IDLE_TIME")
	connMaxLifetime := viper.GetDuration("REDIS_CONN_MAX_LIFETIME")
	streamPoolSize := viper.GetInt("REDIS_STREAM_POOL_SIZE")
	streamMinIdleConns := viper.GetInt("REDIS_STREAM_MIN_IDLE_CONNS")

	copier.CopyWithOption(&Redis, RedisConf{
		Host:     viper.GetString("REDIS_HOST"),
		Port:     viper.GetString("REDIS_PORT"),
		Password: viper.GetString("REDIS_PASSWORD"),
		DB:       viper.GetInt("REDIS_DB"),
	}, opt)

	if poolSize > 0 {
		Redis.PoolSize = poolSize
	}
	if minIdleConns > 0 {
		Redis.MinIdleConns = minIdleConns
	}
	if poolTimeout > 0 {
		Redis.PoolTimeout = poolTimeout
	}
	if dialTimeout > 0 {
		Redis.DialTimeout = dialTimeout
	}
	if readTimeout > 0 {
		Redis.ReadTimeout = readTimeout
	}
	if writeTimeout > 0 {
		Redis.WriteTimeout = writeTimeout
	}
	if connMaxIdleTime > 0 {
		Redis.ConnMaxIdleTime = connMaxIdleTime
	}
	if connMaxLifetime > 0 {
		Redis.ConnMaxLifetime = connMaxLifetime
	}
	if streamPoolSize > 0 {
		Redis.StreamPoolSize = streamPoolSize
	}
	if streamMinIdleConns > 0 {
		Redis.StreamMinIdleConns = streamMinIdleConns
	}
}


