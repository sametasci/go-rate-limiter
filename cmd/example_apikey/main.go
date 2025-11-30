package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	limiter := goratelimiter.NewFixedWindowLimiter(10, time.Second)
	defer limiter.Stop()

	mux := http.NewServeMux()

	mux.Handle("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"missing X-API-Key"}`))
			return
		}
		fmt.Fprintf(w, "Hello, API key: %s, time: %s\n", apiKey, time.Now().Format(time.RFC3339))
	}))

	keyFunc := func(r *http.Request) string {
		return r.Header.Get("X-API-Key")
	}

	handler := goratelimiter.Middleware(
		limiter,
		goratelimiter.Config{KeyFunc: keyFunc},
	)(mux)

	addr := ":8081"
	log.Printf("API Key example server listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
