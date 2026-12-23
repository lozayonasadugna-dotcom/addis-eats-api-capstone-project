package main

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/menu"
	"github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project/internal/order"
)

type envelope map[string]any

type meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

func writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) {
	for k, vals := range headers {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string, fields map[string]string, headers http.Header) {
	errObj := map[string]any{
		"code":    code,
		"message": message,
	}
	if len(fields) > 0 {
		errObj["fields"] = fields
	}
	writeJSON(w, status, envelope{"error": errObj}, headers)
}

func (app *application) badRequest(w http.ResponseWriter, message string) {
	writeError(w, http.StatusBadRequest, "bad_request", message, nil, nil)
}

func (app *application) unauthorized(w http.ResponseWriter, message string) {
	writeError(w, http.StatusUnauthorized, "unauthorized", message, nil, nil)
}

func (app *application) forbidden(w http.ResponseWriter, message string) {
	writeError(w, http.StatusForbidden, "forbidden", message, nil, nil)
}

func (app *application) notFound(w http.ResponseWriter, message string) {
	writeError(w, http.StatusNotFound, "not_found", message, nil, nil)
}

func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
	writeError(w, http.StatusUnprocessableEntity, "validation_failed", "validation failed", fields, nil)
}

func (app *application) rateLimitExceeded(w http.ResponseWriter, retryAfterSec int) {
	h := http.Header{}
	if retryAfterSec < 1 {
		retryAfterSec = 1
	}
	h.Set("Retry-After", string(rune('0'+(retryAfterSec%10))))
	writeError(w, http.StatusTooManyRequests, "rate_limited", "rate limit exceeded", nil, h)
}

func (app *application) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, menu.ErrNotFound), errors.Is(err, order.ErrNotFound):
		app.notFound(w, "resource not found")
	case errors.Is(err, menu.ErrConflict):
		writeError(w, http.StatusConflict, "conflict", "resource already exists", nil, nil)
	case errors.Is(err, order.ErrIllegalTransition):
		app.failedValidation(w, map[string]string{"status": err.Error()})
	default:
		app.logger.Error("internal_error",
			"request_id", requestIDFromContext(r.Context()),
			"error", err.Error(),
		)
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error", nil, nil)
	}
}
