package main

import (
	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/order"
)

type claims struct {
	Subject string
	Role    order.Role
}

func (app *application) canViewOrder(c claims, o order.Order) bool {
	switch c.Role {
	case order.RoleCustomer:
		return o.UserID == c.Subject
	case order.RoleCourier:
		return o.CourierID != "" && o.CourierID == c.Subject
	case order.RoleRestaurant:
		return o.RestaurantID == c.Subject
	default:
		return false
	}
}

func (app *application) canModifyOrder(c claims, o order.Order) bool {
	return app.canViewOrder(c, o)
}
