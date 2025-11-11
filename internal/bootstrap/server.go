package bootstrap

import (
	"context"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"

	"git.elitepro.ltd/micro-services/mailbox-proto/gen/mailbox/v1/v1connect"
	"git.elitepro.ltd/micro-services/mailbox/internal/config"
	"git.elitepro.ltd/micro-services/mailbox/internal/service/v1mailbox"
	"git.elitepro.ltd/micro-services/mailbox/internal/utils/database"
	"git.elitepro.ltd/micro-services/mailbox/internal/utils/server"
)

var ser = server.New()

func serverStart() error {
	cfg := config.GetConfig().Server
	return ser.RunWithConfig(context.Background(), &cfg, func() (string, http.Handler) {
		return v1connect.NewMailboxServiceHandler(
			v1mailbox.New(database.GetDB()),
			connect.WithInterceptors(validate.NewInterceptor()),
		)
	})
}

func serverStop(ctx context.Context) error {
	return ser.Stop(ctx)
}
