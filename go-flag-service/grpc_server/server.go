package grpc_server

import (
	"goplay/api/gen/proto/protoconnect"
	"goplay/api/grpc_server/handlers"
	"net/http"

	"connectrpc.com/connect"
	"connectrpc.com/validate"
)

func Start() {
	flagServer := handlers.NewFlagService()
	mux := http.NewServeMux()
	path, handler := protoconnect.NewFlagServiceHandler(
		flagServer,
		connect.WithInterceptors(validate.NewInterceptor()),
	)
	mux.Handle(path, handler)
	p := new(http.Protocols)
	p.SetHTTP1((true))

	p.SetUnencryptedHTTP2(true)
	s := http.Server{
		Addr:      "localhost:5050",
		Handler:   mux,
		Protocols: p,
	}

	err := s.ListenAndServe()
	if err != nil {
		panic(err)
	}
}
