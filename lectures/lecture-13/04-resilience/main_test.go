package main

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestRetryUsesExponentialBackoff(t *testing.T) {
	delivery := &DeliveryClient{failures: 2}
	var delays []time.Duration
	wait := func(_ context.Context, delay time.Duration) error {
		delays = append(delays, delay)
		return nil
	}
	err := Retry(t.Context(), 3, 100*time.Millisecond, wait, func() error {
		return delivery.Schedule("order-1")
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond}
	if !reflect.DeepEqual(delays, want) {
		t.Fatalf("delays=%v, want %v", delays, want)
	}
	if !delivery.scheduled["order-1"] {
		t.Fatal("delivery was not scheduled")
	}
}

func TestRetryDoesNotRepeatPermanentError(t *testing.T) {
	wantErr := errors.New("invalid request")
	calls := 0
	wait := func(context.Context, time.Duration) error {
		t.Fatal("unexpected backoff")
		return nil
	}
	err := Retry(t.Context(), 3, time.Millisecond, wait, func() error {
		calls++
		return wantErr
	})
	if !errors.Is(err, wantErr) || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestCircuitBreakerRejectsAndRecovers(t *testing.T) {
	delivery := &DeliveryClient{failures: 2}
	breaker := NewCircuitBreaker(2, time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	call := func() error { return delivery.Schedule("order-1") }
	_ = breaker.Execute(now, call)
	_ = breaker.Execute(now, call)
	if breaker.state != Open {
		t.Fatalf("state=%s, want open", breaker.state)
	}
	if err := breaker.Execute(now, call); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("got %v, want ErrCircuitOpen", err)
	}
	if delivery.calls != 2 {
		t.Fatalf("open circuit called delivery %d times", delivery.calls)
	}
	delivery.failures = 0
	if err := breaker.Execute(now.Add(2*time.Second), call); err != nil {
		t.Fatal(err)
	}
	if breaker.state != Closed {
		t.Fatalf("state=%s, want closed", breaker.state)
	}
}
