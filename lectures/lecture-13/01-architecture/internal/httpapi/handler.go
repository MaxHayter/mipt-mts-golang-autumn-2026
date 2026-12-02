package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"lecture13/01-architecture/internal/order"
)

type Orders interface {
	Place(context.Context, []order.Item) (order.Order, error)
	Get(context.Context, int64) (order.Order, error)
}

type createItem struct {
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
	UnitPrice int64  `json:"unit_price"`
}

type createRequest struct {
	Items []createItem `json:"items"`
}

type orderResponse struct {
	ID    int64 `json:"id"`
	Total int64 `json:"total"`
}

// NewHandler настраивает HTTP-маршруты заказов.
func NewHandler(orders Orders) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		var req createRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			writeError(w, order.ErrInvalid)
			return
		}
		items := make([]order.Item, len(req.Items))
		for i, item := range req.Items {
			items[i] = order.Item{SKU: item.SKU, Quantity: item.Quantity, UnitPrice: item.UnitPrice}
		}
		o, err := orders.Place(r.Context(), items)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, o)
	})
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeError(w, order.ErrInvalid)
			return
		}
		o, err := orders.Get(r.Context(), id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, o)
	})
	return mux
}

// writeJSON записывает заказ в HTTP-ответ.
func writeJSON(w http.ResponseWriter, status int, o order.Order) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(orderResponse{ID: o.ID, Total: o.Total})
}

// writeError преобразует ошибку заказа в HTTP-статус.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, order.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, order.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, order.ErrLimitExceeded):
		status = http.StatusUnprocessableEntity
	}
	http.Error(w, http.StatusText(status), status)
}
