package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"connectrpc.com/connect"

	v1 "git.elitepro.ltd/micro-services/template-proto/gen/template/v1"
	"git.elitepro.ltd/micro-services/template-proto/gen/template/v1/v1connect"
)

func main() {
	client := v1connect.NewTemplateServiceClient(http.DefaultClient, "http://localhost:9981")

	helloResp, err := client.Hello(context.Background(), connect.NewRequest(&v1.HelloRequest{Name: "world"}))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("helloResp.Msg.Message:", helloResp.Msg.GetMessage())

	useValidatorResp, err := client.UseValidator(context.Background(), connect.NewRequest(&v1.UseValidatorRequest{
		Name: "WWW",
		Age:  18,
	}))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("useValidatorResp.Msg.Success:", useValidatorResp.Msg.GetSuccess())
}
