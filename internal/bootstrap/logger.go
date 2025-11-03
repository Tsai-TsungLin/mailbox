package bootstrap

import (
	"git.elitepro.ltd/micro-services/template/internal/config"
	"git.elitepro.ltd/micro-services/template/internal/utils/logger"
)

func loggerSetup() {
	logger.Setup(config.GetConfig().Log)
}
