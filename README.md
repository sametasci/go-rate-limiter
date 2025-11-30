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

## Installation

```bash
go get github.com/sametasci/go-rate-limiter
```

## Quick Start (IP Based Limiting)

This example creates a rate limiter that allows **5 requests per second** per IP address using the **Token Bucket** algorithm.

```go
package main

import (
	"net/http"
	"time"
	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	// Create a TokenBucket limiter: Capacity=5, RefillRate=5 tokens/sec
	limiter := goratelimiter.NewTokenBucketLimiter(5, 5)
	// Don't forget to stop the cleanup goroutine when app exits
	defer limiter.Stop()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	// Apply middleware (Default config uses IP address as key)
	handler := goratelimiter.Middleware(limiter, goratelimiter.Config{})(mux)

	http.ListenAndServe(":8080", handler)
}
```

## Advanced Usage (API Key Limiting)

You can define a custom `KeyFunc` to rate limit based on headers, cookies, or any request property.

```go
package main

import (
	"net/http"
	"time"
	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	// Fixed Window: 10 requests per minute
	limiter := goratelimiter.NewFixedWindowLimiter(10, time.Minute)
	defer limiter.Stop()

	// Custom function to extract API Key from header
	keyFunc := func(r *http.Request) string {
		return r.Header.Get("X-API-Key")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Secret Data"))
	})

	// Apply middleware with custom config
	handler := goratelimiter.Middleware(limiter, goratelimiter.Config{
		KeyFunc: keyFunc,
	})(mux)

	http.ListenAndServe(":8080", handler)
}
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
