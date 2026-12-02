// Клиент с интерсептором замера времени, токеном на каждый вызов и
// политикой повторов из service config.
//
//	go run ./07-interceptors/client
//	go run ./07-interceptors/client -token wrong
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	sessionpb "lecture10/07-interceptors/session"
)

func timing(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	start := time.Now()
	err := invoker(ctx, method, req, reply, cc, opts...)
	fmt.Printf("  [client] %s code=%s %v\n", method, status.Code(err), time.Since(start).Round(time.Microsecond))
	return err
}

// tokenAuth кладёт токен в metadata каждого вызова.
type tokenAuth struct{ token string }

func (t tokenAuth) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"access-token": t.token}, nil
}

// Без TLS токен летит открытым текстом — допустимо только для демо.
func (t tokenAuth) RequireTransportSecurity() bool { return false }

// Повторять только Unavailable: сервер не принял запрос, повтор безопасен.
const retryPolicy = `{"methodConfig": [{
  "name": [{"service": "session.v1.AuthChecker"}],
  "retryPolicy": {
    "maxAttempts": 3,
    "initialBackoff": "0.1s",
    "maxBackoff": "1s",
    "backoffMultiplier": 2,
    "retryableStatusCodes": ["UNAVAILABLE"]
  }
}]}`

func main() {
	token := flag.String("token", "secret", "access-token")
	flag.Parse()

	conn, err := grpc.NewClient("localhost:8090",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(timing),
		grpc.WithPerRPCCredentials(tokenAuth{token: *token}),
		grpc.WithDefaultServiceConfig(retryPolicy),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := sessionpb.NewAuthCheckerClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-request-id", "req-42")

	id, err := client.Create(ctx, &sessionpb.Session{Login: "ivanov", UserAgent: "chrome"})
	if err != nil {
		fmt.Println("Create:", status.Code(err), status.Convert(err).Message())
		return
	}
	sess, err := client.Check(ctx, id)
	if err != nil {
		fmt.Println("Check:", status.Code(err))
		return
	}
	fmt.Println("Check: login =", sess.GetLogin())
}
