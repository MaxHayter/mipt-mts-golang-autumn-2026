// gRPC-сервер сессий: только unary-вызовы.
//
//	go run ./05-grpc/server
//	go run ./05-grpc/server -delay 2s   # медленный Check для демо дедлайна
package main

import (
	"flag"
	"log"
	"net"

	"google.golang.org/grpc"

	"lecture10/05-grpc/session"
)

func main() {
	addr := flag.String("addr", ":8090", "адрес")
	delay := flag.Duration("delay", 0, "задержка Check")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer()
	session.RegisterAuthCheckerServer(srv, newAuthServer(*delay))

	log.Println("gRPC слушает", *addr)
	log.Fatal(srv.Serve(lis))
}
