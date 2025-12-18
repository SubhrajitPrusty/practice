package main

// Start server
// Flag: -http starts http server
// Flag: -grpc starts grpc server
import (
	"flag"
	"fmt"

	"goplay/api/grpc_server"
	"goplay/api/http_server"
)

func main() {
	httpFlag := flag.Bool("http", false, "Start HTTP server")
	grpcFlag := flag.Bool("grpc", false, "Start gRPC server")
	flag.Parse()

	if *httpFlag {
		fmt.Println("Starting HTTP server...")
		http_server.Start()
	} else if *grpcFlag {
		fmt.Println("Starting gRPC server...")
		grpc_server.Start()
	} else {
		fmt.Println("Please specify a server to start using -http or -grpc flag")
	}
}
