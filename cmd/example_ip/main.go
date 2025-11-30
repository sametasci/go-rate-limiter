package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	goratelimiter "github.com/sametasci/go-rate-limiter"
)

func main() {
	limiter := goratelimiter.NewTokenBucketLimiter(5, 5)

	defer limiter.Stop()

	mux := http.NewServeMux()

	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from IP-based limiter! Time: %s\n", time.Now().Format(time.RFC3339))
	}))

	handler := goratelimiter.Middleware(limiter, goratelimiter.Config{})(mux)

	addr := ":8080"
	log.Printf("IP example server listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
