package main

import (
	"errors"
	"fmt"
	"sync"
)

type Order struct {
	ID    int
	Total int64
}

type Event struct {
	ID      string
	OrderID int
	Bonus   int64
}

type Store struct {
	mu     sync.Mutex
	nextID int
	orders map[int]Order
	outbox []Event
}

type Tx struct {
	nextID int
	orders map[int]Order
	outbox []Event
}

func NewStore() *Store {
	return &Store{nextID: 1, orders: make(map[int]Order)}
}

func saveOrder(nextID *int, orders map[int]Order, total int64) Order {
	o := Order{ID: *nextID, Total: total}
	*nextID++
	orders[o.ID] = o
	return o
}

func (s *Store) SaveOrder(total int64) Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	return saveOrder(&s.nextID, s.orders, total)
}

// InTransaction применяет изменения только при успехе; при ошибке откатывает их.
func (s *Store) InTransaction(fn func(*Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := &Tx{
		nextID: s.nextID,
		orders: make(map[int]Order, len(s.orders)),
		outbox: append([]Event(nil), s.outbox...),
	}
	for id, o := range s.orders {
		tx.orders[id] = o
	}
	if err := fn(tx); err != nil {
		return err
	}
	s.nextID = tx.nextID
	s.orders = tx.orders
	s.outbox = tx.outbox
	return nil
}

// PlaceWithoutOutbox сохраняет заказ и публикует событие без общей транзакции.
func PlaceWithoutOutbox(s *Store, publisher Publisher, total int64) error {
	o := s.SaveOrder(total)
	return publisher.Publish(Event{
		ID:      fmt.Sprintf("event-%d", o.ID),
		OrderID: o.ID,
		Bonus:   o.Total / 100,
	})
}

// PlaceWithOutbox сохраняет заказ и событие outbox в одной транзакции.
func PlaceWithOutbox(s *Store, total int64) error {
	return s.InTransaction(func(tx *Tx) error {
		o := saveOrder(&tx.nextID, tx.orders, total)
		tx.outbox = append(tx.outbox, Event{
			ID:      fmt.Sprintf("event-%d", o.ID),
			OrderID: o.ID,
			Bonus:   o.Total / 100,
		})
		return nil
	})
}

func (s *Store) Pending() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Event(nil), s.outbox...)
}

func (s *Store) Counts() (orders, pending int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.orders), len(s.outbox)
}

func (s *Store) MarkSent(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, event := range s.outbox {
		if event.ID == id {
			s.outbox = append(s.outbox[:i], s.outbox[i+1:]...)
			return
		}
	}
}

type Publisher interface {
	Publish(Event) error
}

// Relay публикует ожидающее событие и удаляет его из outbox после успеха.
func Relay(s *Store, publisher Publisher) error {
	pending := s.Pending()
	if len(pending) == 0 {
		return nil
	}
	event := pending[0]
	if err := publisher.Publish(event); err != nil {
		return err
	}
	s.MarkSent(event.ID)
	return nil
}

type Broker struct {
	failures int
	events   []Event
}

// Publish доставляет событие или имитирует временный сбой брокера.
func (b *Broker) Publish(event Event) error {
	if b.failures > 0 {
		b.failures--
		return errors.New("broker unavailable")
	}
	b.events = append(b.events, event)
	return nil
}

type Consumer struct {
	seen    map[string]bool
	bonuses map[int]int64
}

// Apply начисляет бонусы один раз для каждого ID события.
func (c *Consumer) Apply(event Event) bool {
	if c.seen == nil {
		c.seen = make(map[string]bool)
		c.bonuses = make(map[int]int64)
	}
	if c.seen[event.ID] {
		return false
	}
	c.seen[event.ID] = true
	c.bonuses[event.OrderID] += event.Bonus
	return true
}

func main() {
	fmt.Println("=== Без Transactional Outbox ===")
	naiveStore := NewStore()
	naiveBroker := &Broker{failures: 1}
	naiveErr := PlaceWithoutOutbox(naiveStore, naiveBroker, 5500)
	orders, _ := naiveStore.Counts()
	fmt.Println("Заказ сохранён, затем публикация события завершилась ошибкой:", naiveErr)
	fmt.Printf("ИТОГ: заказов=%d, доставлено событий=%d - заказ есть, а бонусное событие потеряно.\n\n",
		orders, len(naiveBroker.events))

	fmt.Println("=== Transactional Outbox ===")
	store := NewStore()
	broker := &Broker{failures: 1}
	if err := PlaceWithOutbox(store, 5500); err != nil {
		panic(err)
	}
	orders, pending := store.Counts()
	fmt.Printf("1. Коммит: заказов=%d, событий в outbox=%d - заказ и событие сохранены атомарно.\n", orders, pending)

	err := Relay(store, broker)
	_, pending = store.Counts()
	fmt.Printf("2. Первая публикация: ошибка=%v, событий в outbox=%d - событие не потеряно.\n", err, pending)
	if err := Relay(store, broker); err != nil {
		panic(err)
	}
	_, pending = store.Counts()
	fmt.Printf("3. Повторная публикация: событий в outbox=%d, доставлено=%d - запись удалена после успеха.\n",
		pending, len(broker.events))
	fmt.Println("4. Гарантия at-least-once: сбой после публикации может привести к повторной доставке.")
	fmt.Println()

	fmt.Println("=== Идемпотентный потребитель ===")
	consumer := &Consumer{}
	first := consumer.Apply(broker.events[0])
	fmt.Printf("Первое event-1: применено=%t, бонусы=%d.\n", first, consumer.bonuses[1])
	second := consumer.Apply(broker.events[0])
	fmt.Printf("Повторное event-1: применено=%t, бонусы=%d - дубликат не меняет состояние.\n",
		second, consumer.bonuses[1])
}
