package main

import (
	"errors"
	"fmt"
)

var ErrInvalidTransition = errors.New("invalid order transition")

type Inventory struct {
	status map[string]string
}

// Reserve - действие Saga: резервирует товар для заказа.
func (i *Inventory) Reserve(orderID string) error {
	if i.status == nil {
		i.status = make(map[string]string)
	}
	switch i.status[orderID] {
	case "":
		i.status[orderID] = "reserved"
		return nil
	case "reserved":
		return nil
	default:
		return ErrInvalidTransition
	}
}

// Release - компенсирующее действие (откат): снимает резерв с товара.
func (i *Inventory) Release(orderID string) bool {
	if i.status[orderID] != "reserved" {
		return false
	}
	i.status[orderID] = "released"
	return true
}

func (i *Inventory) Status(orderID string) string {
	if i.status[orderID] == "" {
		return "released"
	}
	return i.status[orderID]
}

type Payment struct {
	status map[string]string
}

// Charge - действие Saga: списывает оплату за заказ.
func (p *Payment) Charge(orderID string) error {
	if p.status == nil {
		p.status = make(map[string]string)
	}
	switch p.status[orderID] {
	case "":
		p.status[orderID] = "charged"
		return nil
	case "charged":
		return nil
	default:
		return ErrInvalidTransition
	}
}

// Refund - компенсирующее действие (откат): возвращает списанную оплату.
func (p *Payment) Refund(orderID string) bool {
	if p.status[orderID] != "charged" {
		return false
	}
	p.status[orderID] = "refunded"
	return true
}

func (p *Payment) Status(orderID string) string {
	if p.status[orderID] == "" {
		return "not charged"
	}
	return p.status[orderID]
}

type Delivery struct {
	available bool
	scheduled map[string]bool
}

// Schedule - действие Saga: планирует доставку заказа.
func (d *Delivery) Schedule(orderID string) error {
	if d.scheduled[orderID] {
		return nil
	}
	if !d.available {
		return errors.New("delivery unavailable")
	}
	if d.scheduled == nil {
		d.scheduled = make(map[string]bool)
	}
	d.scheduled[orderID] = true
	return nil
}

func (d *Delivery) Status(orderID string) string {
	if d.scheduled[orderID] {
		return "scheduled"
	}
	return "unscheduled"
}

type OrderSaga struct {
	inventory *Inventory
	payment   *Payment
	delivery  *Delivery
}

// PlaceOrder выполняет действия Saga по порядку, а при ошибке запускает откаты в обратном порядке.
func (s *OrderSaga) PlaceOrder(orderID string) error {
	fmt.Println("1. Действие: резервируем товар для", orderID)
	if err := s.inventory.Reserve(orderID); err != nil {
		return fmt.Errorf("place order: reserve: %w", err)
	}
	fmt.Println("   Товар зарезервирован.")
	fmt.Println("2. Действие: списываем оплату")
	if err := s.payment.Charge(orderID); err != nil {
		s.inventory.Release(orderID)
		return fmt.Errorf("place order: charge: %w", err)
	}
	fmt.Println("   Оплата списана.")
	fmt.Println("3. Действие: планируем доставку")
	if err := s.delivery.Schedule(orderID); err != nil {
		fmt.Println("   Ошибка доставки:", err)
		fmt.Println("4. Компенсация: возвращаем оплату")
		s.payment.Refund(orderID)
		fmt.Println("5. Компенсация: снимаем резерв")
		s.inventory.Release(orderID)
		return fmt.Errorf("place order: %w", err)
	}
	return nil
}

func main() {
	fmt.Println("=== Saga: доставка недоступна после резерва и оплаты ===")
	inventory := &Inventory{}
	payment := &Payment{}
	delivery := &Delivery{available: false}
	saga := &OrderSaga{inventory: inventory, payment: payment, delivery: delivery}

	err := saga.PlaceOrder("order-1")
	fmt.Println("Оформление заказа завершилось ошибкой:", err)
	fmt.Printf("ИТОГ: товар=%s, оплата=%s, доставка=%s.\n",
		inventory.Status("order-1"), payment.Status("order-1"), delivery.Status("order-1"))
	fmt.Println("Выполненные шаги компенсированы, но промежуточные состояния могли быть видимы.")
	fmt.Println()

	refund := payment.Refund("order-1")
	release := inventory.Release("order-1")
	fmt.Printf("Повторные компенсации: возврат=%t, снятие резерва=%t - новых эффектов нет.\n", refund, release)
}
