package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/logging"
)

type Logger interface {
	Printf(ctx context.Context, format string, v ...interface{})
}

type LoggerLevel = logging.LogLevelT

const (
	LoggerLevelError LoggerLevel = iota
	LoggerLevelWarn
	LoggerLevelInfo
	LoggerLevelDebug
)

type Option struct {
	redis.Options

	LoggerLevel LoggerLevel
	Logger      Logger
}
