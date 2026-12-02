// gRPC-клиент: сгенерированный клиент, статус-коды и дедлайн.
//
//	go run ./05-grpc/client
//	go run ./05-grpc/client -timeout 500ms   # против сервера с -delay 2s
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"lecture10/05-grpc/session"
)

func main() {
	addr := flag.String("addr", "localhost:8090", "адрес сервера")
	timeout := flag.Duration("timeout", time.Second, "дедлайн на каждый вызов")
	flag.Parse()

	// NewClient не подключается сразу: соединение поднимется при первом вызове.
	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := session.NewAuthCheckerClient(conn)

	call := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), *timeout)
	}

	ctx, cancel := call()
	id, err := client.Create(ctx, &session.Session{Login: "ivanov", UserAgent: "chrome"})
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Create:", id.GetId())

	start := time.Now()
	ctx, cancel = call()
	sess, err := client.Check(ctx, id)
	cancel()
	if err != nil {
		st := status.Convert(err)
		fmt.Printf("Check: code=%s msg=%q через %v\n", st.Code(), st.Message(), time.Since(start).Round(time.Millisecond))
		return
	}
	fmt.Printf("Check: login=%s user_agent=%s\n", sess.GetLogin(), sess.GetUserAgent())

	ctx, cancel = call()
	del, err := client.Delete(ctx, id)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Delete: deleted =", del.GetDeleted())

	ctx, cancel = call()
	_, err = client.Check(ctx, id)
	cancel()
	if st, ok := status.FromError(err); ok {
		fmt.Printf("Check после Delete: code=%s msg=%q\n", st.Code(), st.Message())
	}

	ctx, cancel = call()
	_, err = client.Create(ctx, &session.Session{})
	cancel()
	fmt.Printf("Create без логина: code=%s\n", status.Code(err))
}
