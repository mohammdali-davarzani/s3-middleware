package config

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	Client *redis.Client
	Ctx    context.Context
}

type Result struct {
	Result interface{}
	Error  error
}

func NewRedisClient(redisHost, redisPort string) *RedisClient {
	redisAddress := fmt.Sprintf(redisHost + ":" + redisPort)

	rdb := redis.NewClient(&redis.Options{
		Addr:       redisAddress,
		Password:   "",
		DB:         0,
		ClientName: "MinioWrapper",
	})

	return &RedisClient{
		Client: rdb,
		Ctx:    context.Background(),
	}
}

func (r *RedisClient) Setkey(key string, data map[string]interface{}) Result {
	if key == "" {
		return Result{Error: fmt.Errorf("key cannot be empty")}
	}

	if len(data) == 0 {
		return Result{Error: fmt.Errorf("data cannot be empty")}
	}

	output, err := r.Client.HSet(r.Ctx, key, data).Result()
	if err != nil {
		return Result{Error: err}
	}
	return Result{Result: output}
}

func (r *RedisClient) GetKey(key string) (map[string]string, error) {
	if key == "" {
		return nil, fmt.Errorf("key cannot be empty")
	}

	data, err := r.Client.HGetAll(r.Ctx, key).Result()

	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("no data found for key: %s", key)
	}

	return data, nil
}
