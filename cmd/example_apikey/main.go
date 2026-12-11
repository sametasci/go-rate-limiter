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
