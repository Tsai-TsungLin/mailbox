package bootstrap

import (
	"context"

	"git.elitepro.ltd/micro-services/template/internal/utils/logger"

	"git.elitepro.ltd/micro-services/template/internal/config"
	"git.elitepro.ltd/micro-services/template/internal/utils/redis"
)

type redisLogger struct{}

func (r redisLogger) Printf(_ context.Context, format string, v ...interface{}) {
	cfg := config.GetConfig()
	switch cfg.Log.Level {
	case logger.LogLevelDebug:
		logger.Debugf(format, v...)
	case logger.LogLevelInfo:
		logger.Infof(format, v...)
	case logger.LogLevelWarn:
		logger.Warnf(format, v...)
	case logger.LogLevelError:
		logger.Errorf(format, v...)
	}
}

func redisSetup() error {
	cfg := config.GetConfig()
	return redis.Setup(cfg.Redis, func(option *redis.Option) {
		option.Logger = redisLogger{}
		switch cfg.Log.Level {
		case logger.LogLevelDebug:
			option.LoggerLevel = redis.LoggerLevelDebug
		case logger.LogLevelInfo:
			option.LoggerLevel = redis.LoggerLevelInfo
		case logger.LogLevelWarn:
			option.LoggerLevel = redis.LoggerLevelWarn
		case logger.LogLevelError:
			option.LoggerLevel = redis.LoggerLevelError
		}
	})
}

func redisClose() error {
	return redis.Close()
}
