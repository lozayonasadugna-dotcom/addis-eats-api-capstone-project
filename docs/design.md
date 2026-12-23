# Addis Eats API — Capstone Design (Module 4, Go)

## Scope & Deliberate Omissions
Addis Eats is a Go REST API for food ordering and delivery in Addis Ababa serving three roles: customers, couriers, and restaurants. In scope for Module 4 are dish catalogue browsing and management, order placement and scoped retrieval, lifecycle transitions, authentication and ownership checks, dish image uploads, notifications, live status streaming, and complaint triage using in-memory stores.

- Out of scope (deliberate):
  - TeleBirr payment gateway: money is modelled in integer santim with fee components, but live charges are deferred
  - Real PostgreSQL database: Module 5 replaces in-memory stores behind existing interfaces
  - Multi-instance hub and rate limiter: per-process in Module 4; shared store in Module 5
  - Support assistant AI: omitted per Day 67 decision record; triage only

## Roles & Transition Rules
- Roles: customer, courier, restaurant (plus operator health/logging)
- States: pending, accepted, preparing, on_the_way, delivered, cancelled
- Legal transitions:
  - pending -> accepted or rejected (restaurant)
  - pending -> cancelled (customer, owner only)
  - accepted -> preparing (restaurant)
  - preparing -> on_the_way (courier, assigned only)
  - on_the_way -> delivered (courier, assigned only)
- Refusals: illegal moves return 422 naming current and target states; unauthorized/non-owned object reads or writes return 404 (indistinguishable existence)

## Endpoint Contract (v1)
- GET /v1/healthcheck (public): readiness and liveness probe
- POST /v1/auth/login (public): credentials to access/refresh token pair
- POST /v1/auth/refresh (public): rotate refresh token
- GET /v1/dishes (public): filtered, clamped, paginated catalogue
- GET /v1/dishes/{id} (public): single dish
- POST /v1/dishes (restaurant): create dish on own menu
- PATCH /v1/dishes/{id} (restaurant): update own dish
- POST /v1/dishes/{id}/image (restaurant): upload dish image; replace/delete previous key
- POST /v1/orders (customer): create order; identity from token, totals computed in domain
- GET /v1/orders (authed): role-scoped order list (user_id, courier_id, or restaurant_id)
- GET /v1/orders/{id} (authed): single order if permitted by policy
- PATCH /v1/orders/{id} (authed): status transition after existence, policy, and domain checks
- POST /v1/complaints (customer): submit complaint for background classification
- GET /v1/orders/{id}/stream (authed): live order status updates (WebSocket)

## Data Model & Invariants
- Entities: User, Dish, Order, OrderItem, Complaint, RefreshToken, StreamTicket
- Invariants:
  - Money in non-negative integer santim; unit_santim copied onto OrderItem
  - Ethiopian mobile numbers sanitized and validated without silently rewriting foreign numbers
  - Each image_key belongs to one dish; uploads delete/replace prior key
  - Every PathValue handler enforces ownership via policy helpers (app.canView / app.canModify)

## Architecture & 12-Step Trace
- Layers: Transport (cmd/api) -> Policy (cmd/api/policy.go) -> Domain (internal/order, internal/menu, internal/user) -> Store (interfaces + mutex-guarded memory stores) -> Services (storage, notify, stream, jobs, ai)
- Middleware order: recoverPanic -> requestID -> logRequest -> secureHeaders -> CORS -> rateLimit -> requireAuth
- PATCH /v1/orders/{id} trace: (1) middleware chain, (2) rate limit, (3) auth, (4) decode/validate, (5) store.ByID, (6) policy.canModify, (7) order.CanTransition, (8) store.SetStatus, (9) hub best-effort publish, (10) pool.Submit notify, (11) writeJSON 200, (12) single structured JSON log with request_id and duration

## Non-Functional Checks & 3-Day Plan
- Targets: local reads under 50ms; 200 requests at 20 concurrency with zero 500s; panic recovery; graceful shutdown within 20s; audit.sh passing; 1 JSON log line per request
- Day 72 (Build I): Must spine + transition grid test + scoped GET /v1/orders -> make verify green on feat/d72-resources
- Day 73 (Build II): Auth hardening, security audit, and end-to-end advanced feature -> audit.sh and Postman matrix green
- Day 74 (Build III): Swagger, 9-section README, decisions table, fresh-clone rehearsal -> clean shutdown_probe.sh
