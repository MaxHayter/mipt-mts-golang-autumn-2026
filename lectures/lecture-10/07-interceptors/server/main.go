// Тот же unary-сервис сессий с цепочкой интерсепторов.
//
//	go run ./07-interceptors/server
//	go run ./07-interceptors/server -flaky   # каждый второй запрос — Unavailable
package main

import (
	"flag"
	"log"
	"net"

	"google.golang.org/grpc"

	"lecture10/07-interceptors/session"
)

func main() {
	token := flag.String("token", "secret", "ожидаемый access-token")
	isFlaky := flag.Bool("flaky", false, "ронять каждый второй запрос")
	flag.Parse()

	// Порядок как у middleware: первый в списке — самый внешний.
	chain := []grpc.UnaryServerInterceptor{logging}
	if *isFlaky {
		chain = append(chain, flaky())
	}
	chain = append(chain, auth(*token))

	srv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(chain...),
		grpc.ChainStreamInterceptor(streamLogging),
	)
	session.RegisterAuthCheckerServer(srv, newAuthServer())

	lis, err := net.Listen("tcp", ":8090")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("gRPC с интерсепторами слушает :8090")
	log.Fatal(srv.Serve(lis))
}
