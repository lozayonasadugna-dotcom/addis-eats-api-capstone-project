package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/menu"
	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/order"
)

func newID(prefix string) string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return prefix + "-fallback"
	}
	return prefix + "-" + hex.EncodeToString(b[:])
}

func buildMeta(page, limit, total int) meta {
	totalPages := 0
	if total > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return meta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}

func (app *application) healthcheck(w http.ResponseWriter, r *http.Request) {
	_ = r
	writeJSON(w, http.StatusOK, envelope{
		"data": map[string]any{
			"status":  "ok",
			"service": "addis-eats-api",
			"version": "v1",
		},
	}, nil)
}

func (app *application) listDishes(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	var fastingPtr *bool
	if raw := qs.Get("fasting"); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			app.failedValidation(w, map[string]string{"fasting": "must be true or false"})
			return
		}
		fastingPtr = &v
	}

	page := 1
	if raw := qs.Get("page"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			app.failedValidation(w, map[string]string{"page": "must be a positive integer"})
			return
		}
		page = v
	}

	limit := 20
	if raw := qs.Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			app.failedValidation(w, map[string]string{"limit": "must be a positive integer"})
			return
		}
		if v > 100 {
			v = 100
		}
		limit = v
	}

	f := menu.Filter{
		RestaurantID: qs.Get("restaurant_id"),
		IsFasting:    fastingPtr,
	}
	dishes, total, err := app.dishes.Page(r.Context(), f, page, limit)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{
		"data": dishes,
		"meta": buildMeta(page, limit, total),
	}, nil)
}

func (app *application) getDish(w http.ResponseWriter, r *http.Request) {
	d, err := app.dishes.ByID(r.Context(), r.PathValue("id"))
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": d}, nil)
}

type createOrderItemInput struct {
	DishID   string `json:"dish_id"`
	Quantity int    `json:"quantity"`
}

type createOrderRequest struct {
	Area  string                 `json:"area"`
	Items []createOrderItemInput `json:"items"`
}

func (app *application) createOrder(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFromContext(r.Context())
	if !ok {
		app.unauthorized(w, "missing claims")
		return
	}
	if c.Role != order.RoleCustomer {
		app.forbidden(w, "only customers can place orders")
		return
	}

	var in createOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "invalid JSON payload")
		return
	}

	fields := map[string]string{}
	if strings.TrimSpace(in.Area) == "" {
		fields["area"] = "must not be empty"
	}
	if len(in.Items) == 0 {
		fields["items"] = "must contain at least one item"
	}
	for i, it := range in.Items {
		if strings.TrimSpace(it.DishID) == "" {
			fields[fmt.Sprintf("items[%d].dish_id", i)] = "must not be empty"
		}
		if it.Quantity < 1 || it.Quantity > 50 {
			fields[fmt.Sprintf("items[%d].quantity", i)] = "must be between 1 and 50"
		}
	}
	if len(fields) > 0 {
		app.failedValidation(w, fields)
		return
	}

	orderID := newID("ord")
	orderItems := make([]order.Item, 0, len(in.Items))
	var restaurantID string
	for i, it := range in.Items {
		d, err := app.dishes.ByID(r.Context(), it.DishID)
		if err != nil {
			fields[fmt.Sprintf("items[%d].dish_id", i)] = "unknown dish_id"
			continue
		}
		if restaurantID == "" {
			restaurantID = d.RestaurantID
		}
		orderItems = append(orderItems, order.Item{
			OrderID:    orderID,
			DishID:     d.ID,
			Quantity:   it.Quantity,
			UnitSantim: d.PriceSantim,
		})
	}
	if len(fields) > 0 {
		app.failedValidation(w, fields)
		return
	}

	sub, del, srv, tot := order.ComputeTotals(strings.TrimSpace(in.Area), orderItems)
	now := time.Now().UTC()
	o := order.Order{
		ID:             orderID,
		UserID:         c.Subject,
		RestaurantID:   restaurantID,
		Area:           strings.TrimSpace(in.Area),
		Status:         order.StatusPending,
		Items:          orderItems,
		SubtotalSantim: sub,
		DeliverySantim: del,
		ServiceSantim:  srv,
		TotalSantim:    tot,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := app.orders.Create(r.Context(), o); err != nil {
		app.handleError(w, r, err)
		return
	}

	hdr := http.Header{}
	hdr.Set("Location", "/v1/orders/"+o.ID)
	writeJSON(w, http.StatusCreated, envelope{"data": o}, hdr)
}

func (app *application) listOrders(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFromContext(r.Context())
	if !ok {
		app.unauthorized(w, "missing claims")
		return
	}

	page := 1
	if raw := r.URL.Query().Get("page"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			page = v
		}
	}
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			if v > 100 {
				v = 100
			}
			limit = v
		}
	}

	f := order.Filter{}
	switch c.Role {
	case order.RoleCustomer:
		f.UserID = c.Subject
	case order.RoleCourier:
		f.CourierID = c.Subject
	case order.RoleRestaurant:
		f.RestaurantID = c.Subject
	}

	orders, total, err := app.orders.Page(r.Context(), f, page, limit)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{
		"data": orders,
		"meta": buildMeta(page, limit, total),
	}, nil)
}

func (app *application) getOrder(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFromContext(r.Context())
	if !ok {
		app.unauthorized(w, "missing claims")
		return
	}

	o, err := app.orders.ByID(r.Context(), r.PathValue("id"))
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	if !app.canViewOrder(c, o) {
		app.notFound(w, "order not found")
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": o}, nil)
}

type patchOrderRequest struct {
	Status string `json:"status"`
}

func (app *application) patchOrder(w http.ResponseWriter, r *http.Request) {
	c, ok := claimsFromContext(r.Context())
	if !ok {
		app.unauthorized(w, "missing claims")
		return
	}

	var in patchOrderRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		app.badRequest(w, "invalid JSON payload")
		return
	}
	if strings.TrimSpace(in.Status) == "" {
		app.failedValidation(w, map[string]string{"status": "must not be empty"})
		return
	}

	o, err := app.orders.ByID(r.Context(), r.PathValue("id"))
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	if !app.canModifyOrder(c, o) {
		app.notFound(w, "order not found")
		return
	}

	next := order.Status(in.Status)
	if !order.CanTransition(o.Status, next, c.Role) {
		app.failedValidation(w, map[string]string{
			"status": fmt.Sprintf("cannot move from %s to %s", o.Status, next),
		})
		return
	}

	if err := app.orders.SetStatus(r.Context(), o.ID, next); err != nil {
		app.handleError(w, r, err)
		return
	}

	updated, err := app.orders.ByID(r.Context(), o.ID)
	if err != nil {
		app.handleError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, envelope{"data": updated}, nil)
}
