# Rate Limiter

A per-client HTTP rate limiter middleware for Go, supporting multiple rate limiting strategies via a clean factory pattern.

## Architecture

```
main.go                         # Server bootstrap, client configs, wiring
internal/
  models/models.go              # Shared types (ClientConfig, RateLimitResult, StrategyType)
  rateLimitingStrategy/
    strategyInterface.go        # RateLimiter interface
    factory.go                  # Factory: config -> concrete strategy
    FixedBucket.go              # Fixed Window algorithm
    SlidingWindow.go            # Sliding Window algorithm
    TokenBucket.go              # Token Bucket algorithm
  store/client_store.go         # Thread-safe map of clientID -> RateLimiter
  middleware/ratelimiter.go     # HTTP middleware that enforces rate limits
```

### Request Flow

```
HTTP Request
  -> Middleware extracts X-API-Key header
  -> ClientStore looks up the limiter for that client
  -> limiter.Allow() checks and returns RateLimitResult
  -> Middleware sets response headers (X-RateLimit-Limit, X-RateLimit-Remaining, Retry-After)
  -> Request is forwarded or rejected with 429
```

## Rate Limiting Strategies

### Fixed Window

Divides time into fixed-size windows. A counter tracks requests in the current window and resets when the window expires.

- **Pros:** Simple, low memory.
- **Cons:** Susceptible to burst traffic at window boundaries (e.g., a client can send 2x the limit across two adjacent windows).

### Sliding Window

Combines counters from the current and previous windows using a weighted average. The previous window's count decays linearly as the current window progresses.

```
weighted_count = prev_counter * (1 - fraction_elapsed) + curr_counter
```

- **Pros:** Smooths out the boundary burst problem of fixed windows.
- **Cons:** Slightly more computation per request.

### Token Bucket

A bucket holds up to `capacity` tokens. Tokens are refilled at a steady rate (`refillRate` tokens/second). Each request consumes one token.

- **Pros:** Allows controlled bursts (up to the bucket capacity) while enforcing a steady average rate.
- **Cons:** Uses floating-point arithmetic for token accounting.

## Configuration

Clients are configured at boot time in `main.go`:

```go
configs := []models.ClientConfig{
    {
        ClientID:    "client-alpha",
        Strategy:    models.TokenBucket,
        MaxRequests: 100,
        WindowSize:  time.Minute,
        RefillRate:  100,            // tokens per WindowSize (token bucket only)
    },
    {
        ClientID:    "client-beta",
        Strategy:    models.FixedWindow,
        MaxRequests: 50,
        WindowSize:  time.Minute,
    },
    {
        ClientID:    "client-gamma",
        Strategy:    models.SlidingWindow,
        MaxRequests: 200,
        WindowSize:  time.Minute,
    },
}
```

| Field         | Description                                          |
|---------------|------------------------------------------------------|
| `ClientID`    | Unique identifier, matched against `X-API-Key` header |
| `Strategy`    | One of `fixed_window`, `sliding_window`, `token_bucket` |
| `MaxRequests` | Maximum allowed requests per window (or bucket capacity) |
| `WindowSize`  | Duration of the rate limit window                    |
| `RefillRate`  | Tokens added per `WindowSize` (token bucket only)    |

## Response Headers

Every response includes:

| Header                  | Description                                      |
|-------------------------|--------------------------------------------------|
| `X-RateLimit-Limit`     | Maximum requests allowed                         |
| `X-RateLimit-Remaining` | Requests remaining in the current window/bucket  |
| `Retry-After`           | Seconds until the client should retry (on 429s)  |

## Running

```bash
go run main.go
```

The server starts on `:8080`.

### Example Requests

```bash
# Health check (exempt from rate limiting)
curl http://localhost:8080/health

# Authenticated request
curl -H "X-API-Key: client-alpha" http://localhost:8080/any-path

# Missing API key -> 401
curl http://localhost:8080/any-path

# Unknown client -> 403
curl -H "X-API-Key: unknown" http://localhost:8080/any-path
```

## Design Decisions

- **Strategy pattern + factory:** Each algorithm implements the `RateLimiter` interface. The factory maps `StrategyType` to a concrete implementation, making it easy to add new strategies without touching existing code.
- **Per-client concurrency:** Each strategy instance holds its own `sync.Mutex`, so clients don't block each other. The `ClientStore` uses `sync.RWMutex` for read-heavy limiter lookups.
- **Middleware as a decorator:** `RateLimit` returns a `func(http.Handler) http.Handler`, composable with any standard `http.Handler` chain.
- **In-memory storage:** All state is in-process. Suitable for single-instance deployments. For distributed setups, the `RateLimiter` interface could be backed by Redis or similar.
