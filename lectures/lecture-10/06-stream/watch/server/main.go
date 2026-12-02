// Сервер сессий с unary-методами и подпиской Watch.
//
//	go run ./06-stream/watch/server
package main

import (
	"log"
	"net"

	"google.golang.org/grpc"

	"lecture10/06-stream/watch/session"
)

func main() {
	lis, err := net.Listen("tcp", ":8090")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer()
	session.RegisterAuthCheckerServer(srv, newAuthServer())

	log.Println("gRPC с Watch слушает :8090")
	log.Fatal(srv.Serve(lis))
}
