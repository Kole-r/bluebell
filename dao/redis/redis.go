package redis

import (
	"bluebell/settings"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func Init() (err error) {
	conf := settings.Conf.Redis
	// 1.初始化redis连接
	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", conf.Host, conf.Port),
		Password: conf.Password,
		DB:       conf.Database,
		PoolSize: conf.PoolSize,
	})
	_, err = rdb.Ping(context.Background()).Result()
	if err != nil {
		return
	}

	return
}

func CloseRedis() {
	if rdb != nil {
		err := rdb.Close()
		if err != nil {
			fmt.Println("Failed to close Redis connection:", err)
		}
	}
}
