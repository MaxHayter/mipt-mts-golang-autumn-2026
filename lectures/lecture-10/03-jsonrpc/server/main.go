// Тот же сервис, кодек JSON-RPC 1.0: можно вызвать без Go-клиента.
//
//	go run ./03-jsonrpc/server
//	echo '{"method":"SessionManager.Create","params":[{"Login":"ivanov","UserAgent":"curl"}],"id":1}' | nc -w1 localhost 8082
package main

import (
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
)

func main() {
	srv := rpc.NewServer()
	if err := srv.Register(NewSessionManager()); err != nil {
		log.Fatal(err)
	}

	lis, err := net.Listen("tcp", ":8082")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("jsonrpc слушает :8082")
	for {
		conn, err := lis.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go srv.ServeCodec(jsonrpc.NewServerCodec(conn))
	}
}
