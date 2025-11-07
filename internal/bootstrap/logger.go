package bootstrap

import (
	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"git.elitepro.ltd/micro-services/mailbox/internal/utils/logger"
)

func loggerSetup() {
	logger.Setup(config.GetConfig().Log)
}
