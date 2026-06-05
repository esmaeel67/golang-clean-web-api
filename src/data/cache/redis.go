package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client

func InitRedis(cfg *config.Config) error {
	redisClient = redis.NewClient(&redis.Options{
		Addr:            fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password:        cfg.Redis.Password,
		DB:              cfg.Redis.Db, // Add DB field to your config if needed
		DialTimeout:     cfg.Redis.DialTimeout * time.Second,
		ReadTimeout:     cfg.Redis.ReadTimeout * time.Second,
		WriteTimeout:    cfg.Redis.WriteTimeout * time.Second,
		PoolSize:        cfg.Redis.PoolSize,
		PoolTimeout:     cfg.Redis.PoolTimeout,
		ConnMaxIdleTime: 500 * time.Millisecond,
	})

	_, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		return err
	}
	return nil
}

func GetRedis() *redis.Client {
	return redisClient
}

func CloseRedis() {
	redisClient.Close()
}

func Set[T any](client *redis.Client, key string, value interface{}, duration time.Duration) error {
	v, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return client.Set(context.Background(), key, v, duration).Err()
}

func Get[T any](client *redis.Client, key string) (T, error) {

	var dest T = *new(T)

	v, err := client.Get(context.Background(), key).Result()

	if err != nil {
		return dest, err
	}

	err = json.Unmarshal([]byte(v), &dest)
	if err != nil {
		return dest, err
	}

	return dest, nil
}
