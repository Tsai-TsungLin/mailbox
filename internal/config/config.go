package config

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"git.elitepro.ltd/micro-services/template/internal/utils/database"
	"git.elitepro.ltd/micro-services/template/internal/utils/logger"
	"git.elitepro.ltd/micro-services/template/internal/utils/redis"
	"git.elitepro.ltd/micro-services/template/internal/utils/server"
	"github.com/duke-git/lancet/v2/random"
	"github.com/duke-git/lancet/v2/slice"
	"github.com/wuchieh/wtype"
)

var (
	envReplacer = strings.NewReplacer(".", "_")
	cfg         Config
)

type Config struct {
	Debug    bool            `mapstructure:"debug"`
	Server   server.Config   `mapstructure:"server"`
	Log      logger.Config   `mapstructure:"log"`
	Database database.Config `mapstructure:"database"`
	Redis    redis.Config    `mapstructure:"redis"`
}

func SetConfig(c Config) {
	cfg = c
}

func GetConfig() Config {
	return cfg
}

func GetEnvReplacer() *strings.Replacer {
	return envReplacer
}

func GetMapStructureForEnv(s []string) []string {
	r := GetEnvReplacer()
	return slice.Map(s, func(_ int, s string) string {
		return strings.ToUpper(r.Replace(s))
	})
}

func GetMapStructure() []string {
	t := reflect.TypeOf(new(Config))
	return getMapStructure(t, "mapstructure")
}

func getMapStructure(t reflect.Type, tag string) []string {
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	var fields []string
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if fTag := f.Tag.Get(tag); fTag != "" {
			switch f.Type.Kind() {
			case reflect.Struct:
				tags := getMapStructure(f.Type, tag)
				for _, s2 := range tags {
					fields = append(fields, fmt.Sprintf("%s.%s", fTag, s2))
				}
			default:
				fields = append(fields, fTag)
			}
		}
	}
	return fields
}

func GetDefault() Config {
	return Config{
		Debug: false,
		Server: server.Config{
			Addr:           ":8080",
			ReadTimeout:    30 * time.Second,
			WriteTimeout:   30 * time.Second,
			IdleTimeout:    60 * time.Second,
			MaxHeaderBytes: int(wtype.MB),
		},
		Log: logger.Config{
			Level:      logger.LogLevelInfo,
			Format:     logger.LogFormatJSON,
			Console:    true,
			OutputPath: "./logs/log.log",
			ErrorPath:  "./logs/error.log",
			MaxSize:    100,
			MaxAge:     30,
			MaxBackups: 10,
			Compress:   true,
		},
		Database: database.Config{
			Host:     "localhost",
			Port:     5432,
			User:     "user",
			Password: "pass",
			Name:     "name",
			SSLMode:  "disable",
			DSN:      "",
		},
		Redis: redis.Config{
			Addr:      "localhost:6379",
			Pass:      "",
			DB:        0,
			KetPrefix: random.RandString(3),
		},
	}
}
