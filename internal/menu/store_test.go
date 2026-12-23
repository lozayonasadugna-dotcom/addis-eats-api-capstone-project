package menu

import (
	"context"
	"errors"
	"testing"
)

func TestMemoryStore_PageFiltersAndPaging(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	if err := Seed(ctx, store); err != nil {
		t.Fatalf("seed failed: %v", err)
	}

	fastingTrue := true
	fastingFalse := false

	cases := []struct {
		name      string
		filter    Filter
		page      int
		limit     int
		wantCount int
		wantTotal int
	}{
		{
			name:      "all dishes clamped limit",
			filter:    Filter{},
			page:      1,
			limit:     999999,
			wantCount: 6,
			wantTotal: 6,
		},
		{
			name:      "fasting only",
			filter:    Filter{IsFasting: &fastingTrue},
			page:      1,
			limit:     20,
			wantCount: 3,
			wantTotal: 3,
		},
		{
			name:      "non-fasting only",
			filter:    Filter{IsFasting: &fastingFalse},
			page:      1,
			limit:     20,
			wantCount: 3,
			wantTotal: 3,
		},
		{
			name:      "page 2 of size 4",
			filter:    Filter{},
			page:      2,
			limit:     4,
			wantCount: 2,
			wantTotal: 6,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, total, err := store.Page(ctx, tc.filter, tc.page, tc.limit)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tc.wantTotal {
				t.Fatalf("total = %d, want %d", total, tc.wantTotal)
			}
			if len(got) != tc.wantCount {
				t.Fatalf("len = %d, want %d", len(got), tc.wantCount)
			}
		})
	}

	if _, err := store.ByID(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
