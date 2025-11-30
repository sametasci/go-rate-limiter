package goratelimiter

import (
	"sync"
	"time"
)

type fixedWindowBucket struct {
	count       int
	windowStart time.Time
}

type FixedWindowLimiter struct {
	mu    sync.RWMutex
	limit int
	win   time.Duration

	buckets map[string]*fixedWindowBucket

	stopCleanup chan struct{}
}

func NewFixedWindowLimiter(limit int, window time.Duration) *FixedWindowLimiter {
	if limit <= 0 {
		panic("limit must be > 0")
	}
	if window <= 0 {
		panic("window must be > 0")
	}

	l := &FixedWindowLimiter{
		limit:       limit,
		win:         window,
		buckets:     make(map[string]*fixedWindowBucket),
		stopCleanup: make(chan struct{}),
	}

	go l.startCleanupLoop(1*time.Minute, 10*time.Minute)

	return l
}

func (l *FixedWindowLimiter) Allow(key string) *RateLimitInfo {
	if key == "" {
		key = "default"
	}

	now := NowFunc()

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &fixedWindowBucket{
			count:       0,
			windowStart: now,
		}
		l.buckets[key] = b
	}

	if now.Sub(b.windowStart) >= l.win {
		b.count = 0
		b.windowStart = now
	}

	resetTime := b.windowStart.Add(l.win)

	retryAfter := time.Duration(0)
	if b.count >= l.limit {
		retryAfter = resetTime.Sub(now)
		if retryAfter < 0 {
			retryAfter = 0
		}
	}

	info := &RateLimitInfo{
		Limit:     l.limit,
		Remaining: l.limit - b.count,
		Reset:     resetTime,
	}

	if b.count < l.limit {
		b.count++
		info.Allowed = true
		info.Remaining = l.limit - b.count
	} else {
		info.Allowed = false
		info.Remaining = 0
		info.RetryAfter = retryAfter
	}

	return info
}

func (l *FixedWindowLimiter) startCleanupLoop(interval, idleDuration time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			l.cleanup(idleDuration)
		case <-l.stopCleanup:
			return
		}
	}
}

func (l *FixedWindowLimiter) cleanup(idleDuration time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := NowFunc()
	threshold := l.win + idleDuration

	for key, b := range l.buckets {
		if now.Sub(b.windowStart) > threshold {
			delete(l.buckets, key)
		}
	}
}

func (l *FixedWindowLimiter) Stop() {
	close(l.stopCleanup)
}
