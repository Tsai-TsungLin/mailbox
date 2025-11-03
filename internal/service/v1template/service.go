package v1template

import (
	"context"

	"git.elitepro.ltd/micro-services/template/internal/utils/logger"

	"connectrpc.com/connect"
	v1 "git.elitepro.ltd/micro-services/template-proto/gen/template/v1"
)

type Service struct{}

func (s Service) UseValidator(ctx context.Context, c *connect.Request[v1.UseValidatorRequest]) (*connect.Response[v1.UseValidatorResponse], error) {
	name := c.Msg.GetName()
	age := c.Msg.GetAge()
	logger.Debugf("name: %s, age: %d", name, age)
	return connect.NewResponse(&v1.UseValidatorResponse{Success: true}), nil
}

func (s Service) Hello(ctx context.Context, c *connect.Request[v1.HelloRequest]) (*connect.Response[v1.HelloResponse], error) {
	resp := connect.NewResponse(&v1.HelloResponse{Message: "Hello " + c.Msg.Name})
	return resp, nil
}
