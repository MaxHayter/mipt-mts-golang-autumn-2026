// Одна и та же сессия в JSON и в protobuf: размер, что лежит в байтах,
// и почему переименование поля в .proto ничего не ломает.
//
//	go run ./04-protobuf
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

type sessionJSON struct {
	Login     string `json:"login"`
	UserAgent string `json:"user_agent"`
}

func main() {
	dataJSON, err := json.Marshal(sessionJSON{Login: "ivanov", UserAgent: "chrome"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("JSON     %d байт: %s\n", len(dataJSON), dataJSON)

	dataPB, err := proto.Marshal(&Session{Login: "ivanov", UserAgent: "chrome"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("protobuf %d байт: %v\n", len(dataPB), dataPB)

	// Разбираем байты вручную: в потоке только номер поля, тип и значение.
	// Имён полей там нет — их знает только .proto.
	for b := dataPB; len(b) > 0; {
		num, typ, n := protowire.ConsumeTag(b)
		b = b[n:]
		val, m := protowire.ConsumeBytes(b)
		b = b[m:]
		fmt.Printf("  поле %d, тип %d (длина+байты), значение %q\n", num, typ, val)
	}

	// Новая версия сервера добавила поле 3. Старый клиент о нём не знает,
	// но разбирает сообщение без ошибки.
	withNew := protowire.AppendTag(dataPB, 3, protowire.VarintType)
	withNew = protowire.AppendVarint(withNew, 1700000000)
	var old Session
	if err := proto.Unmarshal(withNew, &old); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("старый клиент, новое поле 3: login=%q user_agent=%q, err=nil\n",
		old.GetLogin(), old.GetUserAgent())
}
