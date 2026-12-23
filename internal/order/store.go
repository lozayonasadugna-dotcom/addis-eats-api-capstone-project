package order

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orders: make(map[string]Order),
	}
}

func cloneOrder(o Order) Order {
	cp := o
	if len(o.Items) > 0 {
		cp.Items = make([]Item, len(o.Items))
		copy(cp.Items, o.Items)
	}
	return cp
}

func (s *MemoryStore) ByID(ctx context.Context, id string) (Order, error) {
	_ = ctx
	s.mu.RLock()
	defer s.mu.RUnlock()

	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return cloneOrder(o), nil
}

func (s *MemoryStore) Page(ctx context.Context, f Filter, page, limit int) ([]Order, int, error) {
	_ = ctx
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	s.mu.RLock()
	matched := make([]Order, 0, len(s.orders))
	for _, o := range s.orders {
		if f.UserID != "" && o.UserID != f.UserID {
			continue
		}
		if f.CourierID != "" && o.CourierID != f.CourierID {
			continue
		}
		if f.RestaurantID != "" && o.RestaurantID != f.RestaurantID {
			continue
		}
		if f.Status != nil && o.Status != *f.Status {
			continue
		}
		matched = append(matched, cloneOrder(o))
	}
	s.mu.RUnlock()

	total := len(matched)
	start := (page - 1) * limit
	if start >= total {
		return []Order{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}

	out := make([]Order, end-start)
	copy(out, matched[start:end])
	return out, total, nil
}

func (s *MemoryStore) Create(ctx context.Context, o Order) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	s.orders[o.ID] = cloneOrder(o)
	return nil
}

func (s *MemoryStore) SetStatus(ctx context.Context, id string, next Status) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	o, ok := s.orders[id]
	if !ok {
		return ErrNotFound
	}
	o.Status = next
	o.UpdatedAt = time.Now().UTC()
	s.orders[id] = cloneOrder(o)
	return nil
}
