package main

import "net/http"

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /v1/healthcheck", app.healthcheck)
	mux.HandleFunc("GET /v1/dishes", app.listDishes)
	mux.HandleFunc("GET /v1/dishes/{id}", app.getDish)

	mux.HandleFunc("POST /v1/orders", app.requireAuth(app.createOrder))
	mux.HandleFunc("GET /v1/orders", app.requireAuth(app.listOrders))
	mux.HandleFunc("GET /v1/orders/{id}", app.requireAuth(app.getOrder))
	mux.HandleFunc("PATCH /v1/orders/{id}", app.requireAuth(app.patchOrder))

	var handler http.Handler = mux
	handler = app.withCORS(handler)
	handler = app.secureHeaders(handler)
	handler = app.logRequest(handler)
	handler = app.withRequestID(handler)
	handler = app.recoverPanic(handler)
	return handler
}
