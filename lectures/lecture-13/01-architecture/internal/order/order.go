package order

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const MaxTotal int64 = 100_000

var (
	ErrInvalid       = errors.New("invalid order")
	ErrNotFound      = errors.New("order not found")
	ErrLimitExceeded = errors.New("order total exceeds limit")
)

// Item описывает одну позицию заказа.
type Item struct {
	SKU       string // Артикул товара (SKU - stock keeping unit), идентификатор товара в каталоге.
	Quantity  int    // Количество единиц товара в заказе.
	UnitPrice int64  // Цена одной единицы товара в копейках.
}

type Order struct {
	ID    int64
	Items []Item
	Total int64
}

// New проверяет позиции, считает сумму и создаёт заказ.
func New(items []Item) (Order, error) {
	if len(items) == 0 {
		return Order{}, ErrInvalid
	}
	normalized := make([]Item, len(items))
	var total int64
	for i, item := range items {
		item.SKU = strings.TrimSpace(item.SKU)
		if item.SKU == "" || item.Quantity <= 0 || item.UnitPrice <= 0 {
			return Order{}, ErrInvalid
		}
		quantity := int64(item.Quantity)
		if item.UnitPrice > MaxTotal/quantity {
			return Order{}, ErrLimitExceeded
		}
		lineTotal := item.UnitPrice * quantity
		if total > MaxTotal-lineTotal {
			return Order{}, ErrLimitExceeded
		}
		total += lineTotal
		normalized[i] = item
	}
	return Order{Items: normalized, Total: total}, nil
}

type Repository interface {
	Create(context.Context, Order) (Order, error)
	ByID(context.Context, int64) (Order, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Place создаёт заказ по бизнес-правилам и сохраняет его.
func (s *Service) Place(ctx context.Context, items []Item) (Order, error) {
	o, err := New(items)
	if err != nil {
		return Order{}, err
	}
	o, err = s.repo.Create(ctx, o)
	if err != nil {
		return Order{}, fmt.Errorf("place order: %w", err)
	}
	return o, nil
}

// Get возвращает заказ по ID.
func (s *Service) Get(ctx context.Context, id int64) (Order, error) {
	if id <= 0 {
		return Order{}, ErrInvalid
	}
	o, err := s.repo.ByID(ctx, id)
	if err != nil {
		return Order{}, fmt.Errorf("get order: %w", err)
	}
	return o, nil
}
