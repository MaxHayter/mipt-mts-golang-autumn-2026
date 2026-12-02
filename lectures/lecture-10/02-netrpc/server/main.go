// Сервис сессий отдельным процессом: net/rpc поверх TCP, кодек gob.
//
//	go run ./02-netrpc/server
package main

import (
	"log"
	"net"
	"net/rpc"
)

func main() {
	srv := rpc.NewServer()
	if err := srv.Register(NewSessionManager()); err != nil {
		log.Fatal(err)
	}

	lis, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("net/rpc слушает :8081")
	srv.Accept(lis)
}
