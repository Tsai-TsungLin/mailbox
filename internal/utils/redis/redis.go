package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"git.elitepro.ltd/micro-services/template/internal/utils"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

var (
	client    *redis.Client
	ketPrefix string
)

func getKey(key string) string {
	if ketPrefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", ketPrefix, key)
}

func Setup(cfg Config, options ...func(*Option)) error {
	mcfg := maintnotifications.DefaultConfig()
	mcfg.Mode = maintnotifications.ModeDisabled
	option := Option{
		Options: redis.Options{
			Addr:                     cfg.Addr,
			Password:                 cfg.Pass,
			DB:                       cfg.DB,
			MaintNotificationsConfig: mcfg,
		},
	}

	for _, f := range options {
		f(&option)
	}

	redis.SetLogLevel(option.LoggerLevel)
	if option.Logger != nil {
		redis.SetLogger(option.Logger)
	}

	client = redis.NewClient(&option.Options)
	ketPrefix = cfg.KetPrefix
	_, err := client.Ping(context.Background()).Result()
	return err
}

func Close() error {
	if client == nil {
		return nil
	}

	return client.Close()
}

// Set 保存資料至 redis
// 資料會先進行 json 序列化
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) (*redis.StatusCmd, error) {
	ctx = utils.HandleContext(ctx)
	m, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return client.
		Set(ctx, getKey(key), m, expiration), nil
}

// Get 從 redis 取得資料
func Get(ctx context.Context, key string) *redis.StringCmd {
	ctx = utils.HandleContext(ctx)
	return client.Get(ctx, getKey(key))
}

// Del 從 redis 刪除資料
func Del(ctx context.Context, key string) *redis.IntCmd {
	ctx = utils.HandleContext(ctx)
	return client.Del(ctx, getKey(key))
}
