# IP to Country Service

REST API service that resolves IP addresses to geographic location (country, city).

## Business Context

This service is designed for **high-traffic public API** - users from the entire internet will query IP locations. 
This context influenced key architectural decisions:

1. **Fiber (fasthttp)** - High-performance HTTP framework with zero memory allocations, designed for high concurrency
2. **Token Bucket Rate Limiting** - Protects against DDOS attacks while allowing legitimate burst traffic
3. **Two Rate Limiter Options** - In-memory (single instance, sharded locks) or Redis (distributed, horizontal scaling)
4. **In-Memory IP Database** - O(log n) binary search provides fast lookups without external DB latency
5. **Pass Values, Not Pointers** - Reduces GC pressure under high concurrency
6. **Interface-based Design** - Easy to swap CSV for MaxMind or other production IP databases

## Features

- IP to location lookup via REST API
- Rate limiting with Token Bucket algorithm (DDOS protection)
- Two rate limiter implementations: in-memory (single instance) and Redis (distributed)
- Extensible datasource architecture (currently CSV, easily extendable to MaxMind, etc.)
- Docker support

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                         HTTP Layer                               │
│  /health    /ready    /v1/find-country?ip=xxx                   │
└─────────────────────────┬───────────────────────────────────────┘
                          │
┌─────────────────────────▼───────────────────────────────────────┐
│                    Rate Limiter Middleware                       │
│         ┌─────────────────────────────────────┐                 │
│         │      RateLimiter Interface          │                 │
│         │  Allow(ctx, key) -> allowed         │                 │
│         └──────────┬──────────────┬───────────┘                 │
│                    │              │                              │
│         ┌──────────▼──┐    ┌──────▼──────┐                      │
│         │   Memory    │    │    Redis    │                      │
│         │ (single pod)│    │(distributed)│                      │
│         └─────────────┘    └─────────────┘                      │
└─────────────────────────┬───────────────────────────────────────┘
                          │
┌─────────────────────────▼───────────────────────────────────────┐
│                      DataSource Layer                            │
│         ┌─────────────────────────────────────┐                 │
│         │      Ip2Country Interface           │                 │
│         │  GetData(ip) -> (IpData, error)     │                 │
│         └──────────┬──────────────┬───────────┘                 │
│                    │              │                              │
│         ┌──────────▼──┐    ┌──────▼──────┐                      │
│         │     CSV     │    │   MaxMind   │                      │
│         │             │    │  (future)   │                      │
│         └─────────────┘    └─────────────┘                      │
└─────────────────────────────────────────────────────────────────┘
```

## Code Conventions

This codebase follows conventions that are readable for developers from different programming language backgrounds:

1. **Pass Values, Not Pointers** - Structs are passed by value to reduce GC pressure. Pointers are used only when mutation is required.

2. **Composition over Inheritance** - Interfaces define behavior contracts. New implementations (e.g., MaxMind datasource) simply implement the interface.

3. **Fail Fast** - All environment variables are validated at startup. Invalid configuration causes immediate failure with clear error message.

4. **Explicit Dependencies** - No global state. All dependencies are passed explicitly through constructors.

5. **Clean Package Structure**:
   - `config/` - Configuration loading and validation
   - `entities/` - Data structures
   - `datasource/` - IP lookup implementations
   - `ratelimiter/` - Rate limiting implementations
   - `server/` - HTTP handlers and middleware

## IP Lookup Algorithm

The service uses **binary search** over IP ranges for O(log n) lookup performance.

**Why not HashMap O(1)?**
- IPv4 has 4.3 billion addresses
- Storing each IP as a key would require ~100+ GB memory
- IP databases use ranges (e.g., `1.0.0.0 - 1.0.255.255 -> Australia`)
- Typical databases have ~500k-1M ranges = ~50-100 MB memory

**How it works:**
1. IP ranges are loaded into memory at startup
2. Ranges are sorted by start IP
3. Input IP is converted to uint32
4. Binary search finds the matching range

### IP to uint32 Conversion

IPv4 address is 4 bytes (each octet 0-255). We convert it to a single `uint32` for fast numeric comparison.

**Example: `192.168.1.1`**

```
┌─────────┬─────────┬─────────┬─────────┐
│   192   │   168   │    1    │    1    │
│ 8 bits  │ 8 bits  │ 8 bits  │ 8 bits  │
└─────────┴─────────┴─────────┴─────────┘
     ↓          ↓         ↓         ↓
   <<24      <<16       <<8       <<0
```

```go
ip[0] << 24  // 192 → 11000000 00000000 00000000 00000000
ip[1] << 16  // 168 → 00000000 10101000 00000000 00000000
ip[2] << 8   //   1 → 00000000 00000000 00000001 00000000
ip[3]        //   1 → 00000000 00000000 00000000 00000001
─────────────────────────────────────────────────────────
OR result:          11000000 10101000 00000001 00000001 = 3232235777
```

This allows simple numeric comparison: `startIP <= ipNum <= endIP`

## Rate Limiting

The service uses **Token Bucket** algorithm for rate limiting with two implementations to choose from.

### Token Bucket Algorithm

Each client (identified by IP) gets a "bucket" with tokens:
- Bucket starts with `capacity` tokens (equal to RPS limit)
- Each request consumes 1 token
- Tokens refill at `refillRate` per second
- If bucket is empty → request denied (429)

```
Initial:     [●●●●●] 5 tokens (RPS=5)
Request 1:   [●●●●○] 4 tokens → allowed
Request 2:   [●●●○○] 3 tokens → allowed
Request 3:   [●●○○○] 2 tokens → allowed
...
Request 5:   [○○○○○] 0 tokens → allowed
Request 6:   [○○○○○] 0 tokens → DENIED (429)
After 1 sec: [●●●●●] refilled → requests allowed again
```

### Which Rate Limiter to Use?

| Scenario | Recommended | Why |
|----------|-------------|-----|
| Single pod/instance | **Memory** | No external dependencies, lower latency |
| Multiple pods (horizontal scaling) | **Redis** | Shared state across all instances |
| Development/testing | **Memory** | Simple setup, no Redis needed |
| Production with k8s autoscaling | **Redis** | Rate limits work correctly across replicas |

### Memory Rate Limiter

Best for: **single instance deployments**

```bash
RATE_LIMITER_TYPE=memory
```

**How it works:**
- Stores token buckets in process memory
- Uses **sharded locks** (16 shards) for high concurrency
- Automatic cleanup of stale buckets every 10 seconds

**Sharded Locks Architecture:**

A single mutex becomes a bottleneck under high load. Solution — split into 16 independent shards:

```
┌─────────────────────────────────────────────────────────┐
│                  MemoryRateLimiter                       │
├─────────────────────────────────────────────────────────┤
│  Shard 0:  [Mutex] + map[string]bucket                  │
│  Shard 1:  [Mutex] + map[string]bucket                  │
│  ...                                                     │
│  Shard 15: [Mutex] + map[string]bucket                  │
└─────────────────────────────────────────────────────────┘

Key routing: shardIndex = fnv32(clientIP) % 16
```

**Pros:** No external dependencies, lowest latency, simple deployment  
**Cons:** Rate limits not shared between pods — each pod has independent limits

### Redis Rate Limiter

Best for: **multi-pod deployments with horizontal scaling**

```bash
RATE_LIMITER_TYPE=redis
REDIS_URL=redis://localhost:6379
RATE_LIMITER_FAIL_OPEN=true
```

**How it works:**
- Stores token buckets in Redis (shared across all pods)
- Uses Lua script for atomic token operations
- Automatic key expiration (TTL 10 seconds)

**Fail-Open Mode:**

If Redis becomes unavailable:
- `RATE_LIMITER_FAIL_OPEN=true` (default) — requests are **allowed** (availability over protection)
- `RATE_LIMITER_FAIL_OPEN=false` — requests are **denied** (protection over availability)

**Pros:** Shared state across all pods, correct rate limiting with autoscaling  
**Cons:** Requires Redis, slightly higher latency (network hop)

### Client Identification

Rate limiting uses **client IP address** as the bucket key (`c.IP()` in Fiber).

**Current setup:** `ProxyHeader` is not configured — works correctly for direct connections.

**Behind a load balancer / reverse proxy:** `c.IP()` returns the proxy's IP, not the client's. All users share one bucket → one user can exhaust the limit for everyone.

To fix, configure Fiber to read the real client IP from proxy headers:

```go
// main.go
app := fiber.New(fiber.Config{
    ProxyHeader: "X-Forwarded-For",  // or "X-Real-IP"
})
```

## API Endpoints

### GET /health
Liveness probe for Kubernetes. Returns 200 with plain text `OK` if the service is running.

### GET /ready
Readiness probe for Kubernetes. Returns 200 with plain text `OK` when the service is ready to accept traffic.

> These endpoints are designed for Kubernetes health checks (livenessProbe / readinessProbe) and are excluded from rate limiting.

### GET /metrics
Prometheus metrics endpoint. Exposes the following metrics:

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `ip2country_http_requests_total` | Counter | method, path, status | Total number of HTTP requests |
| `ip2country_http_request_duration_seconds` | Histogram | method, path | Duration of HTTP requests in seconds |
| `ip2country_ratelimit_denied_total` | Counter | ip | Total number of requests denied by rate limiter |

### GET /v1/find-country?ip={ip_address}
Lookup country and city for an IP address.

**Success Response (200):**
```json
{"country": "GB", "city": "London"}
```

**Error Responses:**
- `400` - Missing or invalid IP parameter
- `404` - IP not found in database
- `429` - Rate limit exceeded

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `LOG_LEVEL` | Logging level (`debug`, `info`, `warn`, `error`) | `info` |
| `RATE_LIMITER_TYPE` | `memory` or `redis` | `memory` |
| `RATE_LIMIT_RPS` | Requests per second limit | `10` |
| `REDIS_URL` | Redis connection URL (required if type=redis) | - |
| `RATE_LIMITER_FAIL_OPEN` | Allow requests if Redis is down | `true` |
| `DATASOURCE_TYPE` | Datasource type (`csv`) | `csv` |
| `DATASOURCE_PATH` | Path to IP database file | - |

## Running Locally

### Prerequisites
- Go 1.24+
- Redis (optional, for distributed rate limiting)

### Quick Start (Development Mode)
The easiest way to run locally:
```bash
make dev
# or
./run-dev.sh
```

This will:
1. Create `.env` from `.env.example` if it doesn't exist
2. Load environment variables from `.env`
3. Display current configuration
4. Validate datasource file exists
5. Start the server

The dev script uses `LOG_LEVEL=debug` by default for detailed logging.

### Run with Go (Manual)
```bash
export DATASOURCE_PATH=./data/ip_database.csv
export RATE_LIMIT_RPS=10
go run .
```

### Run with Docker
```bash
docker-compose up --build
```

This starts:
- `app` on port 8080 (with Redis rate limiter)
- `redis` on port 6379

## Testing

```bash
make test            # Run all tests
```

## Testing the API

### Automated API Tests
Run comprehensive API tests:
```bash
./test-api.sh        # Test on default port 8080
./test-api.sh 8080   # Test on custom port
```

This will test all endpoints including rate limiting.

### Manual Testing

```bash
# Health check
curl http://localhost:8080/health

# Ready check
curl http://localhost:8080/ready

# Metrics (Prometheus format)
curl http://localhost:8080/metrics

# IP lookup
curl "http://localhost:8080/v1/find-country?ip=2.22.233.255"
# Response: {"country":"GB","city":"London"}

# Rate limit test (after exceeding limit)
# Response: {"error":"rate limit exceeded"}
```

## CSV Database Format

```csv
start_ip,end_ip,country,city
1.0.0.0,1.0.0.255,AU,Sydney
2.22.0.0,2.22.255.255,GB,London
```

## Extending the Service

### Adding a new DataSource (e.g., MaxMind)

1. Create `datasource/maxmind_datasource.go`
2. Implement the `Ip2Country` interface:
```go
type Ip2Country interface {
    GetData(ctx context.Context, ip string) (entities.IpData, error)
}
```
3. Add initialization logic in `main.go`

### Adding a new Rate Limiter

1. Create new file in `ratelimiter/`
2. Implement the `RateLimiter` interface:
```go
type RateLimiter interface {
    Allow(ctx context.Context, key string) (allowed bool)
    Close() error
}
```
3. Add initialization logic in `ratelimiter/interface.go`
