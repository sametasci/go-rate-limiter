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
