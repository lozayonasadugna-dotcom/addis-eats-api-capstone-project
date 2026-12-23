package menu

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrNotFound = errors.New("dish not found")
	ErrConflict = errors.New("dish conflict")
)

type Dish struct {
	ID           string `json:"id"`
	RestaurantID string `json:"restaurant_id"`
	Name         string `json:"name"`
	PriceSantim  int64  `json:"price_santim"`
	IsFasting    bool   `json:"is_fasting"`
	IsAvailable  bool   `json:"is_available"`
	ImageKey     string `json:"image_key,omitempty"`
	ImageType    string `json:"image_type,omitempty"`
}

type Filter struct {
	RestaurantID string
	IsFasting    *bool // nil means "do not filter"
	Available    *bool // nil means "do not filter"
}

type Store interface {
	ByID(ctx context.Context, id string) (Dish, error)
	Page(ctx context.Context, f Filter, page, limit int) ([]Dish, int, error)
	Create(ctx context.Context, d Dish) error
	Update(ctx context.Context, d Dish) error
}

func NewDish(id, restaurantID, name string, priceSantim int64, isFasting bool) (Dish, error) {
	name = strings.TrimSpace(name)
	if name == "" || priceSantim <= 0 {
		return Dish{}, errors.New("invalid dish domain input")
	}
	return Dish{
		ID:           id,
		RestaurantID: restaurantID,
		Name:         name,
		PriceSantim:  priceSantim,
		IsFasting:    isFasting,
		IsAvailable:  true,
	}, nil
}
