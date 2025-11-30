package goratelimiter

import (
	"sync"
	"time"
)

type slidingWindowBucket struct {
	timestamps []time.Time
}

type SlidingWindowLimiter struct {
	mu    sync.RWMutex
	limit int
	win   time.Duration

	buckets map[string]*slidingWindowBucket

	stopCleanup chan struct{}
}

func NewSlidingWindowLimiter(limit int, window time.Duration) *SlidingWindowLimiter {
	if limit <= 0 {
		panic("limit must be > 0")
	}
	if window <= 0 {
		panic("window must be > 0")
	}

	l := &SlidingWindowLimiter{
		limit:       limit,
		win:         window,
		buckets:     make(map[string]*slidingWindowBucket),
		stopCleanup: make(chan struct{}),
	}

	go l.startCleanupLoop(1*time.Minute, 10*time.Minute)

	return l
}

func (l *SlidingWindowLimiter) Allow(key string) *RateLimitInfo {
	if key == "" {
		key = "default"
	}

	now := NowFunc()
	cutoff := now.Add(-l.win)

	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &slidingWindowBucket{
			timestamps: make([]time.Time, 0, l.limit),
		}
		l.buckets[key] = b
	}

	i := 0
	for _, ts := range b.timestamps {
		if ts.After(cutoff) {
			break
		}
		i++
	}
	if i > 0 && i <= len(b.timestamps) {
		b.timestamps = b.timestamps[i:]
	}

	var resetTime time.Time
	if len(b.timestamps) > 0 {
		resetTime = b.timestamps[0].Add(l.win)
	} else {
		resetTime = now
	}

	retryAfter := time.Duration(0)
	if len(b.timestamps) >= l.limit {
		oldestExpiry := b.timestamps[0].Add(l.win)
		retryAfter = oldestExpiry.Sub(now)
		if retryAfter < 0 {
			retryAfter = 0
		}
		resetTime = oldestExpiry
	}

	info := &RateLimitInfo{
		Limit:     l.limit,
		Remaining: l.limit - len(b.timestamps),
		Reset:     resetTime,
	}

	if len(b.timestamps) < l.limit {
		b.timestamps = append(b.timestamps, now)
		info.Allowed = true
		info.Remaining = l.limit - len(b.timestamps)
	} else {
		info.Allowed = false
		info.Remaining = 0
		info.RetryAfter = retryAfter
	}

	return info
}

func (l *SlidingWindowLimiter) startCleanupLoop(interval, idleDuration time.Duration) {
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

func (l *SlidingWindowLimiter) cleanup(idleDuration time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := NowFunc()

	for key, b := range l.buckets {
		if len(b.timestamps) == 0 {
			delete(l.buckets, key)
			continue
		}

		lastRequest := b.timestamps[len(b.timestamps)-1]

		if now.Sub(lastRequest) > (l.win + idleDuration) {
			delete(l.buckets, key)
		}
	}
}

func (l *SlidingWindowLimiter) Stop() {
	close(l.stopCleanup)
}
