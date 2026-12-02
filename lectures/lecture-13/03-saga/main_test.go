package main

import "testing"

func TestFailedDeliveryCompensates(t *testing.T) {
	inventory := &Inventory{}
	payment := &Payment{}
	delivery := &Delivery{available: false}
	saga := &OrderSaga{inventory: inventory, payment: payment, delivery: delivery}
	if err := saga.PlaceOrder("order-1"); err == nil {
		t.Fatal("order unexpectedly succeeded")
	}
	if inventory.Status("order-1") != "released" {
		t.Fatalf("inventory was not released: %s", inventory.Status("order-1"))
	}
	if payment.Status("order-1") != "refunded" {
		t.Fatalf("payment was not refunded: %s", payment.Status("order-1"))
	}
	if delivery.Status("order-1") != "unscheduled" {
		t.Fatalf("unexpected delivery: %s", delivery.Status("order-1"))
	}
}

func TestCompensationIsIdempotent(t *testing.T) {
	inventory := &Inventory{}
	payment := &Payment{}
	if err := inventory.Reserve("order-1"); err != nil {
		t.Fatal(err)
	}
	if err := payment.Charge("order-1"); err != nil {
		t.Fatal(err)
	}
	if !payment.Refund("order-1") || payment.Refund("order-1") {
		t.Fatal("refund must run once")
	}
	if !inventory.Release("order-1") || inventory.Release("order-1") {
		t.Fatal("release must run once")
	}
}

func TestSuccessfulOrderDoesNotCompensate(t *testing.T) {
	inventory := &Inventory{}
	payment := &Payment{}
	delivery := &Delivery{available: true}
	saga := &OrderSaga{inventory: inventory, payment: payment, delivery: delivery}
	if err := saga.PlaceOrder("order-1"); err != nil {
		t.Fatal(err)
	}
	if inventory.Status("order-1") != "reserved" ||
		payment.Status("order-1") != "charged" ||
		delivery.Status("order-1") != "scheduled" {
		t.Fatal("successful order was compensated")
	}
}

func TestSuccessfulOrderRetryKeepsEffects(t *testing.T) {
	inventory := &Inventory{}
	payment := &Payment{}
	delivery := &Delivery{available: true}
	saga := &OrderSaga{inventory: inventory, payment: payment, delivery: delivery}
	if err := saga.PlaceOrder("order-1"); err != nil {
		t.Fatal(err)
	}
	if err := saga.PlaceOrder("order-1"); err != nil {
		t.Fatal(err)
	}
	if inventory.Status("order-1") != "reserved" ||
		payment.Status("order-1") != "charged" ||
		delivery.Status("order-1") != "scheduled" {
		t.Fatal("retry changed successful order")
	}
}

func TestCompensatedOrderCannotRestart(t *testing.T) {
	inventory := &Inventory{}
	payment := &Payment{}
	delivery := &Delivery{available: true}
	saga := &OrderSaga{inventory: inventory, payment: payment, delivery: delivery}
	delivery.available = false
	if err := saga.PlaceOrder("order-1"); err == nil {
		t.Fatal("order unexpectedly succeeded")
	}
	delivery.available = true
	if err := saga.PlaceOrder("order-1"); err == nil {
		t.Fatal("compensated order restarted with refunded payment")
	}
	if inventory.Status("order-1") != "released" || payment.Status("order-1") != "refunded" {
		t.Fatalf("unexpected final state: inventory=%s payment=%s",
			inventory.Status("order-1"), payment.Status("order-1"))
	}
}
