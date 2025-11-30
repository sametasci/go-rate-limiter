package goratelimiter

import (
	"math"
	"sync"
	"time"
)

type tokenBucket struct {
	tokens     float64
	capacity   float64
	lastRefill time.Time
}

type TokenBucketLimiter struct {
	mu      sync.RWMutex
	buckets map[string]*tokenBucket

	capacity float64
	fillRate float64

	stopCleanup chan struct{}
}

func NewTokenBucketLimiter(capacity float64, fillRate float64) *TokenBucketLimiter {
	if capacity <= 0 {
		panic("capacity must be greater than 0")
	}
	if fillRate <= 0 {
		panic("fillRate must be greater than 0")
	}

	l := &TokenBucketLimiter{
		buckets:     make(map[string]*tokenBucket),
		capacity:    capacity,
		fillRate:    fillRate,
		stopCleanup: make(chan struct{}),
	}

	go l.startCleanupLoop(1*time.Minute, 10*time.Minute)

	return l
}

func (l *TokenBucketLimiter) Allow(key string) *RateLimitInfo {
	if key == "" {
		key = "default"
	}

	now := NowFunc()

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &tokenBucket{
			tokens:     l.capacity,
			capacity:   l.capacity,
			lastRefill: now,
		}

		l.buckets[key] = b
	}

	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		refill := elapsed * l.fillRate
		if refill > 0 {
			b.tokens = math.Min(b.capacity, b.tokens+refill)
			b.lastRefill = now
		}
	}

	timeToFull := time.Duration(0)
	if b.tokens < b.capacity {
		needed := b.capacity - b.tokens
		secondsToFull := needed / l.fillRate
		timeToFull = time.Duration(secondsToFull * float64(time.Second))
	}
	resetTime := now.Add(timeToFull)

	retryAfter := time.Duration(0)
	if b.tokens < 1 {
		needed := 1.0 - b.tokens
		secondsToNext := needed / l.fillRate
		retryAfter = time.Duration(secondsToNext * float64(time.Second))
	}

	info := &RateLimitInfo{
		Limit:     int(l.capacity),
		Remaining: int(b.tokens),
		Reset:     resetTime,
	}

	if b.tokens >= 1 {
		b.tokens -= 1
		info.Allowed = true
		info.Remaining = int(b.tokens)
	} else {
		info.Allowed = false
		info.RetryAfter = retryAfter
	}

	return info
}

func (l *TokenBucketLimiter) startCleanupLoop(interval, ttl time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			l.cleanup(ttl)
		case <-l.stopCleanup:
			return
		}
	}
}

func (l *TokenBucketLimiter) cleanup(ttl time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := NowFunc()
	for key, b := range l.buckets {
		if now.Sub(b.lastRefill) > ttl {
			delete(l.buckets, key)
		}
	}
}

func (l *TokenBucketLimiter) Stop() {
	close(l.stopCleanup)
}
