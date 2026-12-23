package order

import (
	"context"
	"errors"
	"testing"
)

func TestCanTransition_FullGrid(t *testing.T) {
	states := []Status{
		StatusPending,
		StatusAccepted,
		StatusPreparing,
		StatusOnTheWay,
		StatusDelivered,
		StatusCancelled,
	}
	roles := []Role{RoleCustomer, RoleCourier, RoleRestaurant}

	allowedCount := 0
	for _, from := range states {
		for _, to := range states {
			for _, role := range roles {
				ok := CanTransition(from, to, role)
				expected := (from == StatusPending && to == StatusAccepted && role == RoleRestaurant) ||
					(from == StatusPending && to == StatusCancelled && role == RoleCustomer) ||
					(from == StatusAccepted && to == StatusPreparing && role == RoleRestaurant) ||
					(from == StatusPreparing && to == StatusOnTheWay && role == RoleCourier) ||
					(from == StatusOnTheWay && to == StatusDelivered && role == RoleCourier)

				if ok != expected {
					t.Fatalf("CanTransition(%s -> %s, %s) = %v, want %v", from, to, role, ok, expected)
				}
				if ok {
					allowedCount++
				}
			}
		}
	}

	if allowedCount != 5 {
		t.Fatalf("allowedCount = %d, want 5", allowedCount)
	}
}

func TestComputeTotalsAndStoreIsolation(t *testing.T) {
	items := []Item{{DishID: "d2", Quantity: 2, UnitSantim: 55000}}
	subtotal, delivery, service, total := ComputeTotals("Bole", items)
	if subtotal != 110000 || delivery != 8000 || service != 5500 || total != 123500 {
		t.Fatalf("unexpected totals: sub=%d del=%d srv=%d tot=%d", subtotal, delivery, service, total)
	}

	ctx := context.Background()
	store := NewMemoryStore()
	o := Order{
		ID:             "o1",
		UserID:         "u1",
		RestaurantID:   "r-yod",
		Area:           "Bole",
		Status:         StatusPending,
		Items:          items,
		SubtotalSantim: subtotal,
		DeliverySantim: delivery,
		ServiceSantim:  service,
		TotalSantim:    total,
	}
	if err := store.Create(ctx, o); err != nil {
		t.Fatalf("create: %v", err)
	}

	items[0].Quantity = 999
	got, err := store.ByID(ctx, "o1")
	if err != nil {
		t.Fatalf("by id: %v", err)
	}
	if got.Items[0].Quantity != 2 {
		t.Fatalf("store mutated by caller slice: %d", got.Items[0].Quantity)
	}

	if err := store.SetStatus(ctx, "o1", StatusAccepted); err != nil {
		t.Fatalf("set status: %v", err)
	}
	if err := store.SetStatus(ctx, "missing", StatusCancelled); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
