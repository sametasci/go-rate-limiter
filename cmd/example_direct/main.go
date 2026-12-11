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
