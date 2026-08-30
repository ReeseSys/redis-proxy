package cache

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisCache struct {
	client              *redis.Client
	clusterClient       *redis.ClusterClient
	streamClient        *redis.Client
	streamClusterClient *redis.ClusterClient
}

type ClusterConfig []Config

func ParseRedisConfig(config Config) ClusterConfig {
	var c ClusterConfig
	hostList := strings.Split(config.Host, ",")
	portList := strings.Split(config.Port, ",")
	if len(hostList) > 1 {
		for index, host := range hostList {
			conf := Config{
				Host:     host,
				Port:     portList[index],
				Password: config.Password,
				DB:       0,
			}
			c = append(c, conf)
		}
	} else {
		conf := Config{
			Host:     config.Host,
			Port:     config.Port,
			Password: config.Password,
			DB:       config.DB,
		}
		c = append(c, conf)
	}
	return c
}

func newRedisCache(conf Config) Cache {
	var client *redis.Client
	var clusterClient *redis.ClusterClient
	var streamClient *redis.Client
	var streamClusterClient *redis.ClusterClient

	streamPoolSize := conf.StreamPoolSize
	if streamPoolSize <= 0 {
		streamPoolSize = 50
	}
	streamMinIdleConns := conf.StreamMinIdleConns
	if streamMinIdleConns <= 0 {
		streamMinIdleConns = 5
	}

	clusterConfig := ParseRedisConfig(conf)
	if len(clusterConfig) == 1 {
		address := fmt.Sprintf("%s:%s", conf.Host, conf.Port)
		// Operational Client
		client = redis.NewClient(&redis.Options{
			Addr:            address,
			Password:        conf.Password,
			DB:              conf.DB,
			PoolSize:        conf.PoolSize,
			MinIdleConns:    conf.MinIdleConns,
			PoolTimeout:     conf.PoolTimeout,
			DialTimeout:     conf.DialTimeout,
			ReadTimeout:     conf.ReadTimeout,
			WriteTimeout:    conf.WriteTimeout,
			ConnMaxIdleTime: conf.ConnMaxIdleTime,
			ConnMaxLifetime: conf.ConnMaxLifetime,
		})
		ctx, cancel := context.WithTimeout(context.Background(), conf.DialTimeout)
		defer cancel()
		_, err := client.Ping(ctx).Result()
		if err != nil {
			log.Fatal("initRedis client.Ping err: ", err)
		}

		// Dedicated Stream / Blocking Client
		streamClient = redis.NewClient(&redis.Options{
			Addr:            address,
			Password:        conf.Password,
			DB:              conf.DB,
			PoolSize:        streamPoolSize,
			MinIdleConns:    streamMinIdleConns,
			PoolTimeout:     conf.PoolTimeout,
			DialTimeout:     conf.DialTimeout,
			ReadTimeout:     0, // 0 for blocking stream reads
			WriteTimeout:    conf.WriteTimeout,
			ConnMaxIdleTime: conf.ConnMaxIdleTime,
			ConnMaxLifetime: conf.ConnMaxLifetime,
		})
		ctxStream, cancelStream := context.WithTimeout(context.Background(), conf.DialTimeout)
		defer cancelStream()
		_, errStream := streamClient.Ping(ctxStream).Result()
		if errStream != nil {
			log.Fatal("initRedis streamClient.Ping err: ", errStream)
		}
	} else {
		var addressList []string
		for _, conf := range clusterConfig {
			address := fmt.Sprintf("%s:%s", conf.Host, conf.Port)
			addressList = append(addressList, address)
		}
		// Operational Cluster Client
		clusterClient = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:           addressList,
			Password:        conf.Password,
			RouteRandomly:   true,
			MaxRetries:      5,
			PoolSize:        conf.PoolSize,
			MinIdleConns:    conf.MinIdleConns,
			PoolTimeout:     conf.PoolTimeout,
			DialTimeout:     conf.DialTimeout,
			ReadTimeout:     conf.ReadTimeout,
			WriteTimeout:    conf.WriteTimeout,
			ConnMaxIdleTime: conf.ConnMaxIdleTime,
			ConnMaxLifetime: conf.ConnMaxLifetime,
			// 允许从副本读取
			// Allow reading from replicas
			ReadOnly: true,
		})
		ctx, cancel := context.WithTimeout(context.Background(), conf.DialTimeout)
		defer cancel()
		_, errPing := clusterClient.Ping(ctx).Result()
		if errPing != nil {
			log.Fatal("initClusterRedis client.Ping err: ", errPing)
		}

		// Dedicated Stream / Blocking Cluster Client
		streamClusterClient = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:           addressList,
			Password:        conf.Password,
			RouteRandomly:   true,
			MaxRetries:      5,
			PoolSize:        streamPoolSize,
			MinIdleConns:    streamMinIdleConns,
			PoolTimeout:     conf.PoolTimeout,
			DialTimeout:     conf.DialTimeout,
			ReadTimeout:     0, // 0 for blocking stream reads
			WriteTimeout:    conf.WriteTimeout,
			ConnMaxIdleTime: conf.ConnMaxIdleTime,
			ConnMaxLifetime: conf.ConnMaxLifetime,
			ReadOnly:        true,
		})
		ctxStream, cancelStream := context.WithTimeout(context.Background(), conf.DialTimeout)
		defer cancelStream()
		_, errStreamPing := streamClusterClient.Ping(ctxStream).Result()
		if errStreamPing != nil {
			log.Fatal("initClusterRedis streamClusterClient.Ping err: ", errStreamPing)
		}
	}
	return &redisCache{
		client:              client,
		clusterClient:       clusterClient,
		streamClient:        streamClient,
		streamClusterClient: streamClusterClient,
	}
}

func (c *redisCache) Set(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	if c.clusterClient != nil {
		return c.clusterClient.Set(ctx, key, value, expiration).Err()
	}
	return c.client.Set(ctx, key, value, expiration).Err()
}

func (c *redisCache) Get(key string) (interface{}, bool) {
	ctx := context.Background()
	if c.clusterClient != nil {
		val, err := c.clusterClient.Get(ctx, key).Result()
		if err != nil {
			return nil, false

		}
		return val, true
	}
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, false
	}
	return val, true
}

func (c *redisCache) Del(key ...string) {
	if c.clusterClient != nil {
		c.clusterClient.Del(context.Background(), key...)
		return
	}
	c.client.Del(context.Background(), key...)
}
