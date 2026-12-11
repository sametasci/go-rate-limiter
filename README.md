# GoRateLimiter

A lightweight, thread-safe, and high-performance rate limiting library for Go. It supports multiple algorithms and includes a ready-to-use `net/http` middleware.

## Features

- ✅ **Pure Go:** No external dependencies.
- ⚙️ **Multiple Algorithms:**
  - **Token Bucket:** Good for allowing bursts of traffic while maintaining a steady rate.
  - **Fixed Window:** Simple and efficient.
  - **Sliding Window:** Smooths out traffic spikes at window boundaries.
- 🌐 **HTTP Middleware:** Seamless integration with `net/http`.
- 🔑 **Flexible Keys:** Rate limit by IP, API Key, User ID, or any custom logic.
- 🧹 **Auto Cleanup:** Automatic background cleanup for unused buckets to prevent memory leaks.
- 🚦 **Standard Headers:** Automatically adds `X-RateLimit-*` and `Retry-After` headers.

## Requirements

- Go 1.25.4 or newer (as declared in `go.mod`)

## Installation

```bash
go get github.com/sametasci/go-rate-limiter
```

## Quick Start (IP Based Limiting)

This example creates a rate limiter that allows **5 requests per second** per IP address using the **Token Bucket** algorithm.

```go
package main

import (
	"log"
	"net/http"

	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	// Token Bucket: capacity 5, refill rate 5 tokens/sec
	limiter := goratelimiter.NewTokenBucketLimiter(5, 5)
	// Stop the background cleanup goroutine when the app exits
	defer limiter.Stop()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!\n"))
	})

	// The default config uses the client IP address as the key
	handler := goratelimiter.Middleware(limiter, goratelimiter.Config{})(mux)

	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
```

## Advanced Usage (API Key Limiting)

You can define a custom `KeyFunc` to rate limit based on headers, cookies, or any request property.

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	// Fixed Window: 10 requests per minute
	limiter := goratelimiter.NewFixedWindowLimiter(10, time.Minute)
	defer limiter.Stop()

	// Rate limit by the X-API-Key header; fall back to the client IP
	// so requests without a key don't all share one bucket
	keyFunc := func(r *http.Request) string {
		if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
			return apiKey
		}
		return goratelimiter.DefaultKeyFunc(r)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			http.Error(w, "missing X-API-Key header", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "Secret data for %s\n", apiKey)
	})

	// Apply middleware with custom config
	handler := goratelimiter.Middleware(limiter, goratelimiter.Config{
		KeyFunc: keyFunc,
	})(mux)

	log.Println("listening on :8081")
	if err := http.ListenAndServe(":8081", handler); err != nil {
		log.Fatal(err)
	}
}
```

## Direct Usage (Without Middleware)

Every limiter can be used on its own, e.g. in a background worker or a CLI tool. Call `Allow(key)` and check the returned `RateLimitInfo`:

- **Allowed:** whether this call is within the limit.
- **Remaining:** calls left in the current window (whole tokens left for Token Bucket).
- **RetryAfter:** how long to wait before trying again (only set when `Allowed` is `false`).

```go
package main

import (
	"fmt"
	"time"

	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	// Fixed Window: 3 jobs per second
	limiter := goratelimiter.NewFixedWindowLimiter(3, time.Second)
	defer limiter.Stop()

	for job := 1; job <= 5; job++ {
		info := limiter.Allow("email-worker")
		if !info.Allowed {
			fmt.Printf("job %d: rate limited, retrying in %s\n", job, info.RetryAfter.Round(time.Second))
			time.Sleep(info.RetryAfter)
			info = limiter.Allow("email-worker")
		}
		fmt.Printf("job %d: processed (remaining: %d)\n", job, info.Remaining)
	}
}
```

Output:

```text
job 1: processed (remaining: 2)
job 2: processed (remaining: 1)
job 3: processed (remaining: 0)
job 4: rate limited, retrying in 1s
job 4: processed (remaining: 2)
job 5: processed (remaining: 1)
```

## HTTP Response

The middleware adds these headers to every response:

| Header | Description |
| --- | --- |
| `X-RateLimit-Limit` | Maximum number of requests (the Token Bucket capacity or the window limit). |
| `X-RateLimit-Remaining` | Requests left for this key. |
| `X-RateLimit-Reset` | Unix timestamp (seconds) when the limit is fully reset. |

When a request is rejected, your handler is not called. The middleware responds with `429 Too Many Requests`, a `Retry-After` header (seconds to wait, at least `1`) and a JSON body. Go prints header names in canonical form (`X-Ratelimit-*`); HTTP header names are case-insensitive.

```http
HTTP/1.1 429 Too Many Requests
Content-Type: application/json
Retry-After: 1
X-Ratelimit-Limit: 5
X-Ratelimit-Remaining: 0
X-Ratelimit-Reset: 1797029341
Content-Length: 47

{"error":"rate limit exceeded","retry_after":1}
```

## Running the Examples

The examples above live in the `cmd/` directory:

```bash
go run ./cmd/example_ip       # Quick Start, listens on :8080
go run ./cmd/example_apikey   # API key limiting, listens on :8081
go run ./cmd/example_direct   # Direct usage, prints to stdout and exits
```

While `example_ip` is running, send a burst of 7 requests: the first 5 return `200`, the rest `429`. The second command repeats the burst with `-i`, so the last response shows the headers and the JSON body:

```bash
curl -s -o /dev/null -w "%{http_code}\n" "http://localhost:8080/?[1-7]"
curl -si "http://localhost:8080/?[1-6]"
```

For `example_apikey`, pass the key in a header:

```bash
curl -i -H "X-API-Key: demo" http://localhost:8081/api
```

## Available Algorithms

### 1. Token Bucket
`NewTokenBucketLimiter(capacity, fillRate)`
- Best for: General purpose APIs where you want to allow short bursts of traffic but enforce a long-term average rate.
- **Capacity:** Maximum number of tokens (burst size).
- **FillRate:** Tokens added per second.

### 2. Fixed Window
`NewFixedWindowLimiter(limit, window)`
- Best for: Simple use cases where strict boundary precision isn't critical.
- **Limit:** Max requests allowed.
- **Window:** Time duration (e.g., `time.Minute`).

### 3. Sliding Window
`NewSlidingWindowLimiter(limit, window)`
- Best for: Strict rate limiting where "boundary bursts" (e.g., 10 reqs at 12:00:59 and 10 reqs at 12:01:01) must be prevented. Slightly higher memory usage than Fixed Window.

## License

MIT
