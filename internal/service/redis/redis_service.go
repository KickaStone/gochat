package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/kickastone/gochat/internal/config"
	"github.com/kickastone/gochat/pkg/zlog"
	"github.com/redis/go-redis/v9"
)

var redisClient *redis.Client
var ctx = context.Background()

func InitRedis() {
	conf := config.GetConfig()
	host := conf.RedisConfig.Host
	port := conf.RedisConfig.Port
	password := conf.RedisConfig.Password
	db := conf.RedisConfig.Db

	addr := fmt.Sprintf("%s:%d", host, port)

	redisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	_, err := redisClient.Ping(ctx).Result()
	if err != nil {
		zlog.Fatalf("Failed to connect to Redis: %+v", err)
	}
}

// SetKey
func SetKey(key string, value interface{}) error {
	return redisClient.Set(ctx, key, value, 0).Err()
}

// SetKeyWithExpire 设置键值对，并设置过期时间
func SetKeyWithExpire(key string, value string, timeout time.Duration) error {
	return redisClient.Set(ctx, key, value, timeout).Err()
}

// GetKeyOrDefault 获取键值对，key不存在时返回空字符串，error = nil
func GetKeyOrDefault(key string) (string, error) {
	value, err := redisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil // key不存在时返回空字符串，无错误
	}
	return value, err // 其他情况直接返回
}

// GetKeyOrError 获取键值对，key不存在时返回错误
func GetKeyOrError(key string) (string, error) {
	value, err := redisClient.Get(ctx, key).Result()
	return value, err
}

// GetKeyWithPrefixOrError 获取带有前缀的键值对，key不存在时返回错误
func GetKeyWithPrefixOrError(prefix string, key string) (string, error) {
	var keys []string
	var err error

	for {
		// 使用keys命令获取所有符合前缀的key
		keys, err = redisClient.Keys(ctx, prefix+"*").Result()
		if err != nil {
			return "", err
		}
		if len(key) == 0 {
			zlog.Info(fmt.Sprintf("key %s 不存在", key))
			return "", redis.Nil
		}
		if len(key) == 1 {
			zlog.Info(fmt.Sprintf("key %s 存在", key))
			return keys[0], nil
		}
		if len(key) > 1 {
			zlog.Error(fmt.Sprintf("key %s 存在多个", key))
			return "", errors.New("key存在多个")
		}
	}
}

// GetKeyWithSuffixOrError 获取带有后缀的键值对，key不存在时返回错误
func GetKeyWithSuffixOrError(suffix string, key string) (string, error) {
	var keys []string
	var err error

	for {
		// 使用keys命令获取所有符合前缀的key
		keys, err = redisClient.Keys(ctx, "*"+suffix).Result()
		if err != nil {
			return "", err
		}
		if len(key) == 0 {
			zlog.Info(fmt.Sprintf("key %s 不存在", key))
			return "", redis.Nil
		}
		if len(key) == 1 {
			zlog.Info(fmt.Sprintf("key %s 存在", key))
			return keys[0], nil
		}
		if len(key) > 1 {
			zlog.Error(fmt.Sprintf("key %s 存在多个", key))
			return "", errors.New("key存在多个")
		}
	}
}

// DelKeyIfExists 删除键值对，key不存在时返回错误
func DelKeyIfExists(key string) error {
	exists, err := redisClient.Exists(ctx, key).Result()
	if err != nil {
		return err
	}
	if exists == 1 { // 键存在
		delErr := redisClient.Del(ctx, key).Err()
		if delErr != nil {
			return delErr
		}
	}
	// 无论键是否存在，都不返回错误
	return nil
}

func DelKeysWithPattern(pattern string) error {
	var keys []string
	var err error

	for {
		// 使用 Keys 命令迭代匹配的键
		keys, err = redisClient.Keys(ctx, pattern).Result()
		if err != nil {
			return err
		}

		// 如果没有更多的键，则跳出循环
		if len(keys) == 0 {
			zlog.Info("没有找到对应key")
			break
		}

		// 删除找到的键
		if len(keys) > 0 {
			_, err = redisClient.Del(ctx, keys...).Result()
			if err != nil {
				return err
			}
			zlog.Info(fmt.Sprintf("成功删除相关对应key: %v", keys))
		}
	}

	return nil
}

// DelKeyWithPrefixIfExists 删除带有前缀的键值对，key不存在时返回错误
func DelKeyWithPrefixIfExists(prefix string) error {
	// var cursor uint64 = 0
	var keys []string
	var err error

	for {
		// 使用 Keys 命令迭代匹配的键
		keys, err = redisClient.Keys(ctx, prefix+"*").Result()
		if err != nil {
			return err
		}

		// 如果没有更多的键，则跳出循环
		if len(keys) == 0 {
			zlog.Info("没有找到相关前缀key")
			break
		}

		// 删除找到的键
		if len(keys) > 0 {
			_, err = redisClient.Del(ctx, keys...).Result()
			if err != nil {
				return err
			}
			zlog.Info(fmt.Sprintf("成功删除相关前缀key: %v", keys))
		}
	}

	return nil
}

// DelKeyWithSuffixIfExists 删除带有后缀的键值对，key不存在时返回错误
func DelKeyWithSuffixIfExists(suffix string) error {
	// var cursor uint64 = 0
	var keys []string
	var err error

	for {
		// 使用 Keys 命令迭代匹配的键
		keys, err = redisClient.Keys(ctx, "*"+suffix).Result()
		if err != nil {
			return err
		}

		// 如果没有更多的键，则跳出循环
		if len(keys) == 0 {
			zlog.Info("没有找到相关前缀key")
			break
		}

		// 删除找到的键
		if len(keys) > 0 {
			_, err = redisClient.Del(ctx, keys...).Result()
			if err != nil {
				return err
			}
			zlog.Info(fmt.Sprintf("成功删除相关前缀key: %v", keys))
		}
	}

	return nil
}

// DeleteAllRedisKeys 删除所有键值对
func DeleteAllRedisKeys() error {
	var cursor uint64
	for {
		keys, nextCursor, err := redisClient.Scan(ctx, cursor, "*", 0).Result()
		if err != nil {
			return err
		}
		cursor = nextCursor

		if len(keys) > 0 {
			_, err := redisClient.Del(ctx, keys...).Result()
			if err != nil {
				return err
			}
		}

		if cursor == 0 {
			break
		}
	}
	return nil
}
