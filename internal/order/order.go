package order

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("order not found")
	ErrIllegalTransition = errors.New("illegal order status transition")
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusAccepted  Status = "accepted"
	StatusPreparing Status = "preparing"
	StatusOnTheWay  Status = "on_the_way"
	StatusDelivered Status = "delivered"
	StatusCancelled Status = "cancelled"
	StatusRejected  Status = "rejected"
)

type Item struct {
	OrderID    string `json:"order_id"`
	DishID     string `json:"dish_id"`
	Quantity   int    `json:"quantity"`
	UnitSantim int64  `json:"unit_santim"`
}

type Order struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	CourierID       string    `json:"courier_id,omitempty"`
	RestaurantID    string    `json:"restaurant_id"`
	Area            string    `json:"area"`
	Status          Status    `json:"status"`
	Items           []Item    `json:"items"`
	SubtotalSantim  int64     `json:"subtotal_santim"`
	DeliverySantim  int64     `json:"delivery_santim"`
	ServiceSantim   int64     `json:"service_santim"`
	TotalSantim     int64     `json:"total_santim"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Filter struct {
	UserID       string
	CourierID    string
	RestaurantID string
	Status       *Status
}

type Store interface {
	ByID(ctx context.Context, id string) (Order, error)
	Page(ctx context.Context, f Filter, page, limit int) ([]Order, int, error)
	Create(ctx context.Context, o Order) error
	SetStatus(ctx context.Context, id string, s Status) error
}

func DeliveryFeeSantim(area string, subtotalSantim int64) int64 {
	if subtotalSantim >= 250000 {
		return 0
	}
	switch area {
	case "Bole":
		return 8000
	case "Ayat":
		return 12000
	case "Lideta":
		return 7000
	case "Piassa":
		return 9000
	default:
		return 10000
	}
}

func ComputeTotals(area string, items []Item) (subtotal, delivery, service, total int64) {
	for _, it := range items {
		subtotal += int64(it.Quantity) * it.UnitSantim
	}
	delivery = DeliveryFeeSantim(area, subtotal)
	service = (subtotal * 5) / 100
	total = subtotal + delivery + service
	return subtotal, delivery, service, total
}
