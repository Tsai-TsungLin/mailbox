package database

import (
	"context"
	"errors"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

// Setup 初始化資料庫
func Setup(cfg Config, options ...func(*gorm.Config)) error {
	var gcfg gorm.Config

	for _, option := range options {
		option(&gcfg)
	}

	var err error
	db, err = gorm.Open(postgres.New(postgres.Config{
		DSN:                  cfg.toDSN(),
		PreferSimpleProtocol: true,
	}), &gcfg)

	return err
}

// Stop 關閉資料庫
func Stop(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	go func() {
		if db == nil {
			return
		}

		_db, err := db.DB()
		if err != nil {
			cancel(err)
			return
		}

		err = _db.Close()
		cancel(err)
	}()

	<-ctx.Done()
	if err := context.Cause(ctx); !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

// GetDB 取得 DB
func GetDB(tx ...*gorm.DB) *gorm.DB {
	result := db
	for _, g := range tx {
		if g != nil {
			result = g
		}
	}
	if result == nil {
		panic("database not setup")
	}
	return result
}

// GetDBContext 取得有 context 的 DB
func GetDBContext(ctx context.Context, tx ...*gorm.DB) *gorm.DB {
	if ctx == nil {
		ctx = context.Background()
	}
	return GetDB(tx...).WithContext(ctx)
}
