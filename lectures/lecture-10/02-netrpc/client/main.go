// Клиент net/rpc. Типы объявлены заново: у клиента и сервера нет общего
// контракта, структуры совпадают только по договорённости.
//
//	go run ./02-netrpc/client
package main

import (
	"fmt"
	"log"
	"net/rpc"
)

type Session struct {
	Login     string
	UserAgent string
}

// Так выглядит Session после того, как коллега в клиенте переименовал поле.
type SessionRenamed struct {
	Username  string
	UserAgent string
}

type SessionID struct {
	ID string
}

func main() {
	client, err := rpc.Dial("tcp", "localhost:8081")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	var id SessionID
	if err = client.Call("SessionManager.Create", Session{Login: "ivanov", UserAgent: "chrome"}, &id); err != nil {
		log.Fatal(err)
	}
	var s Session
	if err = client.Call("SessionManager.Check", id, &s); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("создали и проверили: %+v\n", s)

	err = client.Call("SessionManager.Check", SessionID{ID: "nope"}, &s)
	fmt.Printf("чужой id: err=%v (тип %T)\n", err, err)

	if err = client.Call("SessionManager.Create", SessionRenamed{Username: "ivanov", UserAgent: "chrome"}, &id); err != nil {
		log.Fatal(err)
	}
	s = Session{}
	if err = client.Call("SessionManager.Check", id, &s); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("после переименования поля: %+v\n", s)
}
