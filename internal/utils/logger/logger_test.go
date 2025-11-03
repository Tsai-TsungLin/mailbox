package logger_test

import (
	"os"
	"testing"

	"git.elitepro.ltd/micro-services/template/internal/utils/logger"
)

func TestLogger(t *testing.T) {
	os.Mkdir("./log", os.ModePerm)
	cfg := logger.Config{
		Level:      "",
		Format:     "json",
		OutputPath: "./log/log.log",
		ErrorPath:  "./log/error.log",
	}

	logger.Setup(cfg)

	defer logger.Sync()

	logger.Info("failed to fetch URL")

	logger.Error("failed to fetch URL")
}
