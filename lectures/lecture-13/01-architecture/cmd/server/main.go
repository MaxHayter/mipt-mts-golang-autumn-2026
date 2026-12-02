//	go run ./01-architecture/cmd/server
//	curl -i -H 'Content-Type: application/json' -d '{"items":[{"sku":"book","quantity":2,"unit_price":2500}]}' localhost:8080/orders
//	curl -i localhost:8080/orders/1
package main

import (
	"log"
	"net/http"
	"time"

	"lecture13/01-architecture/internal/httpapi"
	"lecture13/01-architecture/internal/memory"
	"lecture13/01-architecture/internal/order"
)

// main собирает зависимости и запускает HTTP-сервер.
func main() {
	store := memory.NewOrderStore()
	service := order.NewService(store)
	handler := httpapi.NewHandler(service)
	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("orders: http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
