package cache

import (
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache 缓存接口
// Cache interface
type Cache interface {
	Set(key string, value interface{}, expiration time.Duration) error
	Get(key string) (interface{}, bool)
	Del(keys ...string)
	GetClient() *redis.Client
	GetClusterClient() *redis.ClusterClient
	GetStreamClient() *redis.Client
	GetStreamClusterClient() *redis.ClusterClient
}

var Global Cache
var once sync.Once

// CacheType 缓存类型
// CacheType cache type
type CacheType string

const (
	Redis CacheType = "redis"
)

func Init(cacheType CacheType, config Config) {
	once.Do(func() {
		Global = NewCache(cacheType, config)
	})
}

type Config struct {
	// 单节点时，正常填。集群时用,号分隔多个地址
	// For a single node, fill in normally. For a cluster, use commas to separate multiple addresses
	Host               string
	// 单节点时，正常填。集群时端口要求一样
	// For a single node, fill in normally. For a cluster, the port requirements are the same
	Port               string
	Password           string
	DB                 int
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

// NewCache 创建新的缓存实例
// NewCache creates a new cache instance
func NewCache(cacheType CacheType, config Config) Cache {
	// 默认使用redis-cache
	// Default to using redis-cache
	return newRedisCache(config)
}

func (c *redisCache) GetClient() *redis.Client {
	return c.client
}

func (c *redisCache) GetClusterClient() *redis.ClusterClient {
	return c.clusterClient
}

func (c *redisCache) GetStreamClient() *redis.Client {
	return c.streamClient
}

func (c *redisCache) GetStreamClusterClient() *redis.ClusterClient {
	return c.streamClusterClient
}
