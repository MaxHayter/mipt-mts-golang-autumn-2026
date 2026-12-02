package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrUnavailable = errors.New("delivery unavailable")
	ErrCircuitOpen = errors.New("circuit open")
)

type DeliveryClient struct {
	failures  int
	calls     int
	scheduled map[string]bool
}

// Schedule планирует доставку, имитируя временные сбои.
func (c *DeliveryClient) Schedule(orderID string) error {
	c.calls++
	if c.scheduled[orderID] {
		return nil
	}
	if c.failures > 0 {
		c.failures--
		return ErrUnavailable
	}
	if c.scheduled == nil {
		c.scheduled = make(map[string]bool)
	}
	c.scheduled[orderID] = true
	return nil
}

type WaitFunc func(context.Context, time.Duration) error

// Retry повторяет временно неудачную операцию с растущей задержкой.
func Retry(ctx context.Context, maxAttempts int, baseDelay time.Duration, wait WaitFunc, op func() error) error {
	if maxAttempts <= 0 {
		return errors.New("max attempts must be positive")
	}
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := op()
		if err == nil {
			return nil
		}
		if !errors.Is(err, ErrUnavailable) || attempt == maxAttempts {
			return err
		}
		delay := baseDelay * (1 << (attempt - 1))
		if err := wait(ctx, delay); err != nil {
			return err
		}
	}
	return nil
}

type State string

const (
	Closed   State = "closed"
	Open     State = "open"
	HalfOpen State = "half-open"
)

type CircuitBreaker struct {
	threshold int
	cooldown  time.Duration
	state     State
	failures  int
	openedAt  time.Time
}

func NewCircuitBreaker(threshold int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{threshold: threshold, cooldown: cooldown, state: Closed}
}

// Execute выполняет операцию и меняет состояние CircuitBreaker по результату.
func (b *CircuitBreaker) Execute(now time.Time, op func() error) error {
	if b.state == Open {
		if now.Sub(b.openedAt) < b.cooldown {
			return ErrCircuitOpen
		}
		b.state = HalfOpen
	}
	err := op()
	if b.state == HalfOpen {
		if err != nil {
			b.open(now)
			return err
		}
		b.reset()
		return nil
	}
	if err == nil {
		b.failures = 0
		return nil
	}
	if errors.Is(err, ErrUnavailable) {
		b.failures++
		if b.failures >= b.threshold {
			b.open(now)
		}
	}
	return err
}

// open размыкает цепь и запоминает время сбоя.
func (b *CircuitBreaker) open(now time.Time) {
	b.state = Open
	b.openedAt = now
}

// reset замыкает цепь и сбрасывает счётчик ошибок.
func (b *CircuitBreaker) reset() {
	b.state = Closed
	b.failures = 0
}

func main() {
	fmt.Println("=== Retry: первые два вызова временно недоступны ===")
	ctx := context.Background()
	delivery := &DeliveryClient{failures: 2}
	var delays []time.Duration
	wait := func(_ context.Context, delay time.Duration) error {
		delays = append(delays, delay)
		return nil
	}
	err := Retry(ctx, 3, 100*time.Millisecond, wait, func() error {
		return delivery.Schedule("order-1")
	})
	fmt.Printf("ИТОГ: ошибка=%v, попыток=%d, задержки перед повторами=%v.\n", err, delivery.calls, delays)
	fmt.Println("Повторяем только временную ошибку; повтор безопасен благодаря идемпотентности по orderID.")
	fmt.Println()

	fmt.Println("=== Circuit Breaker: порог - 2 сбоя, cooldown - 1s ===")
	breakerDelivery := &DeliveryClient{failures: 2}
	breaker := NewCircuitBreaker(2, time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	call := func() error { return breakerDelivery.Schedule("order-2") }
	first := breaker.Execute(now, call)
	second := breaker.Execute(now, call)
	fmt.Printf("1. Два вызова вернули ошибки: первый=%v, второй=%v.\n", first, second)
	fmt.Printf("   Состояние=%s - достигнут порог, цепь разомкнута.\n", breaker.state)

	rejected := breaker.Execute(now, call)
	fmt.Printf("2. Вызов при Open: ошибка=%v, обращений к доставке=%d - нового вызова не было.\n",
		rejected, breakerDelivery.calls)

	breakerDelivery.failures = 0
	probe := breaker.Execute(now.Add(2*time.Second), call)
	fmt.Printf("3. Контрольная проба после cooldown: ошибка=%v, состояние=%s - вызовы снова разрешены.\n",
		probe, breaker.state)
}
