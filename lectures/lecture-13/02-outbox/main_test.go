package main

import (
	"errors"
	"testing"
)

func TestTransactionRollsBack(t *testing.T) {
	store := NewStore()
	wantErr := errors.New("stop")
	err := store.InTransaction(func(tx *Tx) error {
		saveOrder(&tx.nextID, tx.orders, 5500)
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got %v, want %v", err, wantErr)
	}
	orders, pending := store.Counts()
	if orders != 0 || pending != 0 {
		t.Fatalf("transaction committed: orders=%d pending=%d", orders, pending)
	}
}

func TestOutboxKeepsEventAfterBrokerFailure(t *testing.T) {
	store := NewStore()
	broker := &Broker{failures: 1}
	if err := PlaceWithOutbox(store, 5500); err != nil {
		t.Fatal(err)
	}
	if err := Relay(store, broker); err == nil {
		t.Fatal("first relay unexpectedly succeeded")
	}
	orders, pending := store.Counts()
	if orders != 1 || pending != 1 {
		t.Fatalf("event lost: orders=%d pending=%d", orders, pending)
	}
	if err := Relay(store, broker); err != nil {
		t.Fatal(err)
	}
	_, pending = store.Counts()
	if pending != 0 || len(broker.events) != 1 {
		t.Fatalf("retry failed: pending=%d delivered=%d", pending, len(broker.events))
	}
}

func TestConsumerDeduplicatesBonus(t *testing.T) {
	consumer := &Consumer{}
	event := Event{ID: "event-1", OrderID: 1, Bonus: 55}
	if !consumer.Apply(event) {
		t.Fatal("first delivery was not applied")
	}
	if consumer.Apply(event) {
		t.Fatal("duplicate delivery was applied")
	}
	if consumer.bonuses[1] != 55 {
		t.Fatalf("bonuses=%d, want 55", consumer.bonuses[1])
	}
}
