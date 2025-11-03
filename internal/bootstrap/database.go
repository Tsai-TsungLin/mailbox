package bootstrap

import (
	"context"
	"time"

	"git.elitepro.ltd/micro-services/template/internal/config"
	"git.elitepro.ltd/micro-services/template/internal/model"
	"git.elitepro.ltd/micro-services/template/internal/utils/database"
	"git.elitepro.ltd/micro-services/template/internal/utils/logger"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

type dbLog struct {
	gormLogger.Config
	level gormLogger.LogLevel
}

func (l dbLog) LogMode(level gormLogger.LogLevel) gormLogger.Interface {
	l.level = level
	return l
}

func (l dbLog) Info(_ context.Context, s string, i ...interface{}) {
	logger.GetLogger().Infof("[GORM] "+s, i...)
}

func (l dbLog) Warn(_ context.Context, s string, i ...interface{}) {
	logger.GetLogger().Warnf("[GORM] "+s, i...)
}

func (l dbLog) Error(_ context.Context, s string, i ...interface{}) {
	logger.GetLogger().Errorf("[GORM] "+s, i...)
}

func (l dbLog) Trace(_ context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if l.level <= gormLogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	switch {
	case err != nil && l.level >= gormLogger.Error:
		logger.GetLogger().Errorf("[GORM] trace error: %v, elapsed: %v, rows: %d, sql: %s", err, elapsed, rows, sql)
	case elapsed > l.SlowThreshold && l.SlowThreshold != 0 && l.level >= gormLogger.Warn:
		logger.GetLogger().Warnf("[GORM] trace elapsed: %v, rows: %d, sql: %s", elapsed, rows, sql)
	case l.level == gormLogger.Info:
		logger.GetLogger().Infof("[GORM] trace elapsed: %v, rows: %d, sql: %s", elapsed, rows, sql)

	}
}

func databaseSetup() error {
	l := &dbLog{
		Config: gormLogger.Config{
			SlowThreshold:             200 * time.Millisecond, // 慢查詢閾值
			IgnoreRecordNotFoundError: true,                   // 預設忽略 gorm.ErrRecordNotFound
			ParameterizedQueries:      false,                  // 可以改 true 來隱藏參數
		},
	}

	switch config.GetConfig().Log.Level {
	case logger.LogLevelDebug:
		l.level = gormLogger.Info
	case logger.LogLevelInfo:
		l.level = gormLogger.Info
	case logger.LogLevelWarn:
		l.level = gormLogger.Warn
	case logger.LogLevelError:
		l.level = gormLogger.Error
	default:
		l.level = gormLogger.Error // 預設至少輸出 error
	}

	return database.Setup(config.GetConfig().Database, func(g *gorm.Config) {
		g.Logger = l
		g.PrepareStmt = true
	})
}

func databaseStop() error {
	return database.Stop(context.Background())
}

func databaseAutoMigrate() error {
	return database.
		GetDB().
		AutoMigrate(model.GetAll()...)
}
