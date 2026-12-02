package order

import (
	"context"
	"errors"
	"testing"
)

type repositoryStub struct {
	created Order
	calls   int
}

func (r *repositoryStub) Create(_ context.Context, o Order) (Order, error) {
	r.calls++
	o.ID = 7
	r.created = o
	return o, nil
}

func (r *repositoryStub) ByID(context.Context, int64) (Order, error) {
	return Order{}, ErrNotFound
}

func TestPlaceValidatesBeforeStorage(t *testing.T) {
	repo := &repositoryStub{}
	service := NewService(repo)
	_, err := service.Place(context.Background(), []Item{{SKU: "book", Quantity: 0, UnitPrice: 2500}})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("got %v, want ErrInvalid", err)
	}
	if repo.calls != 0 {
		t.Fatalf("storage called %d times", repo.calls)
	}
}

func TestPlaceCalculatesTotal(t *testing.T) {
	repo := &repositoryStub{}
	service := NewService(repo)
	o, err := service.Place(context.Background(), []Item{
		{SKU: "  book  ", Quantity: 2, UnitPrice: 2500},
		{SKU: "pen", Quantity: 1, UnitPrice: 500},
	})
	if err != nil {
		t.Fatal(err)
	}
	if o.ID != 7 || o.Total != 5500 {
		t.Fatalf("unexpected order: %+v", o)
	}
	if repo.created.Items[0].SKU != "book" {
		t.Fatalf("SKU was not normalized: %q", repo.created.Items[0].SKU)
	}
}

func TestPlaceEnforcesOrderLimit(t *testing.T) {
	repo := &repositoryStub{}
	service := NewService(repo)
	_, err := service.Place(context.Background(), []Item{{SKU: "laptop", Quantity: 2, UnitPrice: 60_000}})
	if !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("got %v, want ErrLimitExceeded", err)
	}
	if repo.calls != 0 {
		t.Fatalf("storage called %d times", repo.calls)
	}
}
