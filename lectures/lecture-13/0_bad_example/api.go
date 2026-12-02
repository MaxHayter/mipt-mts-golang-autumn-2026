// go run ./0_bad_example
// curl -i -H 'Content-Type: application/json' -d '{"items":[{"sku":"book","quantity":2,"unit_price":2500}]}' localhost:8080/orders
// curl -i localhost:8080/orders/1
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// Item описывает одну позицию заказа.
type Item struct {
	SKU       string `json:"sku"`        // Артикул товара (SKU - stock keeping unit), идентификатор товара в каталоге.
	Quantity  int    `json:"quantity"`   // Количество единиц товара в заказе.
	UnitPrice int64  `json:"unit_price"` // Цена одной единицы товара в копейках.
}

type Order struct {
	ID    int64  `json:"id"`
	Items []Item `json:"items"`
	Total int64  `json:"total"`
}

var (
	orderDB       = make(map[int64]Order)
	nextID  int64 = 1
)

// createOrderHandler разбирает JSON, считает сумму и сохраняет заказ.
func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	var order Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	for _, item := range order.Items {
		order.Total += item.UnitPrice * int64(item.Quantity)
	}
	order.ID = nextID
	nextID++
	orderDB[order.ID] = order
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(order)
}

// getOrderHandler возвращает заказ по ID из URL.
func getOrderHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	order, ok := orderDB[id]
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(order)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", createOrderHandler)
	mux.HandleFunc("GET /orders/{id}", getOrderHandler)

	log.Println("listening on 127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
