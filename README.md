# Addis Eats API — Capstone Project

A Go REST API for food ordering and delivery in Addis Ababa built for IBT College Canada CodeOps (Module 4, Backend Track), covering customers, couriers, and restaurants with a single error door, JSON response envelopes, integer-santim money handling, and interface-backed in-memory stores ready for Module 5 PostgreSQL swaps.

## Inventory
| Area | What Exists | Verified Against |
|---|---|---|
| Endpoints | /v1/healthcheck, /v1/dishes, /v1/dishes/{id}, /v1/orders, /v1/orders/{id}, /v1/orders/{id} (PATCH), plus planned auth, uploads, complaints, and stream routes | docs/design.md and cmd/api/routes.go |
| Middleware | recoverPanic, withRequestID, logRequest, secureHeaders, withCORS, requireAuth | routes.go and middleware.go |
| Interfaces | menu.Store, order.Store (plus planned storage, notify, ai, jobs, stream) | internal/menu/menu.go, internal/order/order.go |
| Background | In-memory stores with sync.RWMutex and slice/struct cloning; pool/scheduler/outbox deferred to build/Module 5 | internal/menu/store.go, internal/order/store.go |
| Security | Deny-by-default role transition grid, 404 on non-owned reads/writes, 422 on illegal state moves, bearer-role spine auth | internal/order/status.go, cmd/api/policy.go, cmd/api/handlers_test.go |
| Config | PORT, ALLOWED_ORIGINS (full .env.example surface in Day 70-74 hardening) | cmd/api/main.go |
| Tests | Package and handler table tests (go test -v ./...) | internal/menu/store_test.go, internal/order/order_test.go, cmd/api/handlers_test.go |

## Running It
From a fresh clone on Windows 10 (Git Bash) or Linux/macOS:

    git clone [https://github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project.git](https://github.com/lozayonasadugna-dotcom/addis-eats-api-capstone-project.git)
    cd addis-eats-api-capstone-project
    export PORT=8080 ALLOWED_ORIGINS=http://localhost:3000
    go test -v ./...
    go run ./cmd/api

On Windows without a gcc/MinGW-w64 toolchain, go test -race requires CGO_ENABLED=1 with a C compiler; use go test -v ./... locally and run -race in a CGO-enabled environment.

## Configuration
| Variable | Meaning | Required | Default |
|---|---|---|---|
| PORT | HTTP listen port | No | 8080 |
| ALLOWED_ORIGINS | CORS Access-Control-Allow-Origin value | No | http://localhost:3000 |
| JWT_SECRET | Signing secret for HS256 access/refresh tokens (Day 73+) | Conditional | unset |
| UPLOAD_DIR | Local storage root for dish images (Day 73+) | No | ./uploads |
| MAX_UPLOAD_BYTES | Upload size ceiling in bytes | No | 5242880 |
| AI_ENABLED | Enables AI triage without blocking offline runs | No | false |

## The API
- Design contract, transition rules, and failure matrix: docs/design.md
- Route wiring and middleware chain: cmd/api/routes.go
- OpenAPI/Swagger annotations and Postman/Newman collection: added under docs/ and postman/ during finalization (Day 74).

## Architecture
- cmd/api: Composition root (main.go), route registration (routes.go), single error/envelope door (errors.go), ownership policy (policy.go), middleware (middleware.go), and HTTP handlers (handlers.go).
- internal/menu: Dish domain model, menu.Store interface, sync.RWMutex memory store returning copies, and seed data (seed.go).
- internal/order: Order domain model, integer-santim fee/total helpers, deny-by-default CanTransition table, and isolated MemoryStore.
- internal/user, internal/auth, internal/storage, internal/notify, internal/ai, internal/jobs, internal/stream: Reserved package boundaries for auth, uploads, notifications, AI triage, worker pools, and WebSocket streaming.

## Decisions
| Decision | One-Line Reason |
|---|---|
| Integer santim for all prices and totals | Binary floats introduce rounding errors on money |
| 2xx data envelope + meta on lists | Consistent client parsing and honest pagination totals |
| 404 for unauthorized/non-owned objects | Prevents disclosing whether an ID exists to another role |
| 422 for illegal status transitions | Distinguishes state-machine violations from missing permissions |
| Store interfaces returning copies | Prevents callers or goroutines from mutating map state outside locks |

## Security
- Ownership checks are enforced via canViewOrder and canModifyOrder on path-ID order reads and transitions.
- Bearer token parsing in the spine (<role>:<subject>) is a stepping stone to full HS256 JWT issuance, refresh rotation, and scripts/audit.sh verification.
- Cross-origin headers, X-Content-Type-Options: nosniff, and X-Frame-Options: DENY are applied on every response.

## Known Limitations
- The WebSocket hub, rate limiter, and outbox/stores are per-process and in-memory; multi-instance deployments require shared stores.
- Live TeleBirr payment charges and support-assistant AI are intentionally excluded from Module 4.
- scripts/audit.sh, scripts/shutdown_probe.sh, and the Makefile verify target are not yet committed in the baseline snapshot.

## Testing
- go test -v ./...: Runs internal/menu, internal/order, and cmd/api table and lifecycle tests (including 404 cross-user checks and 422 transition refusals).
- go test -race ./...: Checks concurrency races across stores and handlers (requires CGO + C compiler).
- Planned make verify / Newman / audit.sh / shutdown_probe.sh suites cover contract assertions, static grep/security checks, and graceful shutdown timing.
