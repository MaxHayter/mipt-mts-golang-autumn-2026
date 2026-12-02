package memory

import (
	"context"
	"sync"

	"lecture13/01-architecture/internal/order"
)

type OrderStore struct {
	mu     sync.RWMutex
	nextID int64
	items  map[int64]order.Order
}

func NewOrderStore() *OrderStore {
	return &OrderStore{nextID: 1, items: make(map[int64]order.Order)}
}

var _ order.Repository = (*OrderStore)(nil)

// Create сохраняет заказ и присваивает ему ID.
func (s *OrderStore) Create(ctx context.Context, o order.Order) (order.Order, error) {
	if err := ctx.Err(); err != nil {
		return order.Order{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	o.ID = s.nextID
	s.nextID++
	s.items[o.ID] = o
	return o, nil
}

// ByID ищет заказ по ID.
func (s *OrderStore) ByID(ctx context.Context, id int64) (order.Order, error) {
	if err := ctx.Err(); err != nil {
		return order.Order{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.items[id]
	if !ok {
		return order.Order{}, order.ErrNotFound
	}
	return o, nil
}
