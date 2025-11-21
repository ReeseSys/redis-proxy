package config

import (
	"fmt"

	"github.com/jinzhu/copier"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

var Redis RedisConf

type RedisConf struct {
	Host     string
	Port     string
	Password string
	// 数据库(0~15)
	// Database (0-15)
	DB int
}

func Init() error {
	// 加载 .env 文件
	// Load .env file
	err := godotenv.Load("./.env")
	if err != nil {
		return fmt.Errorf("error loading .env file: %v", err)
	}
	// 加载环境变量到 viper
	// Load environment variables into viper
	viper.AutomaticEnv()

	opt := copier.Option{IgnoreEmpty: true}

	redisConf(opt) // Redis

	return nil
}

func redisConf(opt copier.Option) {
	Redis = RedisConf{
		Host:     "127.0.0.1",
		Port:     "6379",
		Password: "password",
		DB:       0,
	}
	copier.CopyWithOption(&Redis, RedisConf{
		Host:     viper.GetString("REDIS_HOST"),
		Port:     viper.GetString("REDIS_PORT"),
		Password: viper.GetString("REDIS_PASSWORD"),
		DB:       viper.GetInt("REDIS_DB"),
	}, opt)
}
