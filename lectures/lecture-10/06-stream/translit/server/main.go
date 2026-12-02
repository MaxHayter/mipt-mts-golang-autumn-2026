// Bidi-stream: сервер читает слова, пока клиент не закроет свою сторону,
// и на каждое сразу отвечает.
//
//	go run ./06-stream/translit/server
package main

import (
	"io"
	"log"
	"net"
	"strings"

	"google.golang.org/grpc"

	translitpb "lecture10/06-stream/translit/translit"
)

type server struct {
	translitpb.UnimplementedTransliterationServer
	r *strings.Replacer
}

func (s *server) EnRu(stream grpc.BidiStreamingServer[translitpb.Word, translitpb.Word]) error {
	for {
		in, err := stream.Recv()
		if err == io.EOF { // клиент вызвал CloseSend
			return nil
		}
		if err != nil {
			return err
		}
		log.Println("получили", in.GetWord())
		if err := stream.Send(&translitpb.Word{Word: s.r.Replace(in.GetWord())}); err != nil {
			return err
		}
	}
}

func main() {
	// Длинные сочетания раньше коротких: Replacer берёт первое
	// совпадение в порядке аргументов.
	r := strings.NewReplacer(
		"shch", "щ", "sh", "ш", "ch", "ч", "zh", "ж", "kh", "х", "ya", "я", "yu", "ю",
		"a", "а", "b", "б", "v", "в", "g", "г", "d", "д", "e", "е", "z", "з",
		"i", "и", "y", "й", "k", "к", "l", "л", "m", "м", "n", "н", "o", "о",
		"p", "п", "r", "р", "s", "с", "t", "т", "u", "у", "f", "ф", "c", "ц",
	)

	lis, err := net.Listen("tcp", ":8091")
	if err != nil {
		log.Fatal(err)
	}
	srv := grpc.NewServer()
	translitpb.RegisterTransliterationServer(srv, &server{r: r})
	log.Println("translit слушает :8091")
	log.Fatal(srv.Serve(lis))
}
