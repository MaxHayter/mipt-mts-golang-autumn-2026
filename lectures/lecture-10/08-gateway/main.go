// Один AuthChecker доступен внутри по gRPC, а снаружи как REST с JSON.
//
//	go run ./08-gateway
//	curl -i -H 'Content-Type: application/json' -d '{"login":"ivanov","user_agent":"curl"}' localhost:8083/v1/sessions
package main

import (
	"context"
	"crypto/rand"
	"log"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"lecture10/08-gateway/session"
)

type authServer struct {
	session.UnimplementedAuthCheckerServer
}

func (authServer) Create(_ context.Context, in *session.Session) (*session.SessionID, error) {
	if in.GetLogin() == "" {
		return nil, status.Error(codes.InvalidArgument, "login is empty")
	}
	return &session.SessionID{Id: rand.Text()}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":8090")
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	session.RegisterAuthCheckerServer(grpcServer, authServer{})
	go func() {
		log.Fatal(grpcServer.Serve(lis))
	}()

	ctx := context.Background()
	gateway := runtime.NewServeMux()
	err = session.RegisterAuthCheckerHandlerFromEndpoint(
		ctx, gateway, "localhost:8090",
		[]grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())},
	)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("gRPC слушает :8090, REST gateway слушает :8083")
	log.Fatal(http.ListenAndServe(":8083", gateway))
}
