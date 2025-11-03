package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"syscall"

	"git.elitepro.ltd/micro-services/template/internal/flags"
	"git.elitepro.ltd/micro-services/template/internal/utils/logger"
)

func Run() {
	// 初始化設定
	initConfig()

	// 初始化日誌
	loggerSetup()
	defer func() {
		_ = logger.Sync()
	}()

	// 初始化資料庫
	if err := databaseSetup(); err != nil {
		logger.Error(fmt.Errorf("database setup fail: %w", err))
		return
	}
	defer func() {
		if err := databaseStop(); err != nil {
			logger.Warn(fmt.Errorf("database stop fail: %w", err))
		}
	}()

	// 自動遷移資料庫
	if flags.AutoMigrate {
		err := databaseAutoMigrate()
		if err != nil {
			logger.Error("資料庫遷移失敗: ", err)
			return
		}
	}

	// 初始化 Redis
	if err := redisSetup(); err != nil {
		logger.Error(fmt.Errorf("redis setup fail: %w", err))
		return
	}
	defer func() {
		if err := redisClose(); err != nil {
			logger.Warn(fmt.Errorf("redis close fail: %w", err))
		}
	}()

	// 初始化信號
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	// 配置上下文
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	// 啟動服務器
	go func() {
		err := serverStart()
		cancel(err)
	}()
	defer func() {
		if err := serverStop(ctx); err != nil {
			logger.Warn(fmt.Errorf("server stop fail: %w", err))
		}
	}()

	// 卡進程
	<-ctx.Done()
	if err := context.Cause(ctx); !errors.Is(err, context.Canceled) {
		logger.Error(err)
	}
}
