package menu

import (
	"context"
	"sync"
)

type MemoryStore struct {
	mu     sync.RWMutex
	dishes map[string]Dish
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		dishes: make(map[string]Dish),
	}
}

func (s *MemoryStore) ByID(ctx context.Context, id string) (Dish, error) {
	_ = ctx
	s.mu.RLock()
	defer s.mu.RUnlock()

	d, ok := s.dishes[id]
	if !ok {
		return Dish{}, ErrNotFound
	}
	return d, nil
}

func (s *MemoryStore) Page(ctx context.Context, f Filter, page, limit int) ([]Dish, int, error) {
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
	matched := make([]Dish, 0, len(s.dishes))
	for _, d := range s.dishes {
		if f.RestaurantID != "" && d.RestaurantID != f.RestaurantID {
			continue
		}
		if f.IsFasting != nil && d.IsFasting != *f.IsFasting {
			continue
		}
		if f.Available != nil && d.IsAvailable != *f.Available {
			continue
		}
		matched = append(matched, d)
	}
	s.mu.RUnlock()

	total := len(matched)
	start := (page - 1) * limit
	if start >= total {
		return []Dish{}, total, nil
	}
	end := start + limit
	if end > total {
		end = total
	}

	out := make([]Dish, end-start)
	copy(out, matched[start:end])
	return out, total, nil
}

func (s *MemoryStore) Create(ctx context.Context, d Dish) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.dishes[d.ID]; exists {
		return ErrConflict
	}
	s.dishes[d.ID] = d
	return nil
}

func (s *MemoryStore) Update(ctx context.Context, d Dish) error {
	_ = ctx
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.dishes[d.ID]; !exists {
		return ErrNotFound
	}
	s.dishes[d.ID] = d
	return nil
}
