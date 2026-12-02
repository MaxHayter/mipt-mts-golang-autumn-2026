// Server-stream: подписка на события сессий. Запустить рядом с сервером
// 06-stream/watch/server и в соседнем терминале дёрнуть 05-grpc/client.
//
//	go run ./06-stream/watch/client
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"lecture10/06-stream/watch/session"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	conn, err := grpc.NewClient("localhost:8090", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	stream, err := session.NewAuthCheckerClient(conn).Watch(ctx, &session.WatchRequest{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("подписались, Ctrl+C — выход")
	for {
		ev, err := stream.Recv()
		if err == io.EOF {
			return
		}
		if status.Code(err) == codes.Canceled {
			fmt.Println("отписались")
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s %s %s\n", ev.GetKind(), ev.GetLogin(), ev.GetId())
	}
}
