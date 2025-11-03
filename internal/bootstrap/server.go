package bootstrap

import (
	"context"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"

	"git.elitepro.ltd/micro-services/template-proto/gen/template/v1/v1connect"
	"git.elitepro.ltd/micro-services/template/internal/config"
	"git.elitepro.ltd/micro-services/template/internal/service/v1template"
	"git.elitepro.ltd/micro-services/template/internal/utils/server"
)

var ser = server.New()

func serverStart() error {
	cfg := config.GetConfig().Server
	return ser.RunWithConfig(context.Background(), &cfg, func() (string, http.Handler) {
		return v1connect.NewTemplateServiceHandler(
			&v1template.Service{},
			connect.WithInterceptors(validate.NewInterceptor()),
		)
	})
}

func serverStop(ctx context.Context) error {
	return ser.Stop(ctx)
}
