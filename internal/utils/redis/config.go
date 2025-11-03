package redis

import "context"

type Logging interface {
	Printf(ctx context.Context, format string, v ...interface{})
}

type Config struct {
	Addr      string `mapstructure:"addr"`
	Pass      string `mapstructure:"pass"`
	DB        int    `mapstructure:"db"`
	KetPrefix string `mapstructure:"key_prefix"`
}
