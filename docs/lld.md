# Fufu backend low-level design

Each feature owns a Go controller and a service. The controller registers its own Gin routes, reads HTTP inputs and writes responses. The service uses typed inputs, enforces product rules and coordinates repository calls. PostgreSQL queries stay in the repositories.

## Startup

[cmd/api/main.go](../backend/cmd/api/main.go) contains startup and route registration. `run` opens the database and media store, builds the services and starts the HTTP server. `newAPIRouter` connects the services to feature controllers. `newHTTPHandler` mounts Gin under `/api/v1/` and registers `/health/live` and `/health/ready` separately.

Requests pass through [CORS and preflight handling](../backend/internal/httpapi/handlers.go) before the HTTP mux. For API `HEAD` requests, the mux sends a copy to Gin as `GET` and Go suppresses the response body. Health checks bypass Gin.

The router creates three groups under `/api/v1`. Each request has a 15-second deadline.

| Group | Checks before the handler | Example |
| --- | --- | --- |
| `public` | No session required | `GET /auth/options` |
| `signedIn` | Active session, CSRF for cookie writes, write rate limit | `POST /me/onboarding` |
| `adult` | Signed-in checks plus completed adult onboarding | `POST /dating-actions` |

The router passes the appropriate group to each controller. Services enforce additional rules such as membership, blocks and moderator privileges. The cleanup worker uses `CleanupService` directly and never starts a router.

## Example · a swipe

```mermaid
sequenceDiagram
    participant Client
    participant Gin as Gin adult group
    participant C as DatingController
    participant S as DatingService
    participant R as Dating repository
    Client->>Gin: POST /api/v1/dating-actions
    Gin->>Gin: Check session, CSRF, age and write limit
    Gin->>C: DatingAction handler
    C->>S: DatingAction(context, actor, input)
    S->>R: Lock both users in order, verify visibility and previous action
    S->>R: Record like or pass
    opt Reciprocal like
        S->>R: Create match and queue notifications
    end
    S->>S: Commit transaction
    S-->>C: Match ID or nil
    C-->>Client: 200 with match_id
```

The service rolls back on failure. The [middleware](../backend/internal/controllers/middleware.go) maps errors to the existing JSON error format. A failed access check stops the Gin chain before the handler reads the body.

## Where to change a feature

| File | Responsibility |
| --- | --- |
| [cmd/api/main.go](../backend/cmd/api/main.go) | Construct `DatingController` with its service and call `InitDatingControllerRoutes(adult)`. |
| [controllers/dating.go](../backend/internal/controllers/dating.go) | Register paths and verbs. Each method returns a `gin.HandlerFunc` that receives a `*gin.Context`. |
| [models/dating.go](../backend/internal/models/dating.go) | Define JSON field names and typed request data for both clients. |
| [services/dating.go](../backend/internal/services/dating.go) | Validate inputs, enforce limits, coordinate locks and commit the transaction. |
| [repositories/dating.go](../backend/internal/repositories/dating.go) | Run parameterized queries using a pool or the transaction supplied by the service. |

For a new endpoint, add the route to the feature's initializer and update the [route contract tests](../backend/cmd/api/routes_test.go). For a new feature, also wire its service in [services.New](../backend/internal/services/service.go) and register its controller in `newAPIRouter`.

Use `ctx.Param("id")` for path parameters and `ctx.Query("cursor")` for pagination. Keep Gin types inside the HTTP layer. The shared decoder limits JSON bodies to 64 KiB, rejects unknown fields and accepts a single JSON value. When a service must check access or rate limits before decoding, pass `jsonBody[T](ctx)` so it can request the typed input after those checks.
