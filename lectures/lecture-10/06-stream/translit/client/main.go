// Bidi-клиент: отправка в одной горутине, чтение в main. Ответы приходят,
// пока отправка ещё идёт.
//
//	go run ./06-stream/translit/client
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	translitpb "lecture10/06-stream/translit/translit"
)

func main() {
	conn, err := grpc.NewClient("localhost:8091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := translitpb.NewTransliterationClient(conn).EnRu(ctx)
	if err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	go func() {
		for _, w := range []string{"privet", "shchuka", "zhuk", "yabloko"} {
			fmt.Printf("%4dms -> %s\n", time.Since(start).Milliseconds(), w)
			if err := stream.Send(&translitpb.Word{Word: w}); err != nil {
				log.Println("send:", err)
				return
			}
			time.Sleep(300 * time.Millisecond)
		}
		stream.CloseSend() // наша сторона закончила, сервер получит io.EOF
	}()

	for {
		out, err := stream.Recv()
		if err == io.EOF { // сервер вернул nil — стрим закрыт
			fmt.Println("стрим закрыт")
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%4dms <- %s\n", time.Since(start).Milliseconds(), out.GetWord())
	}
}
