package goratelimiter

import (
	"net"
	"net/http"
	"time"
)

type RateLimitInfo struct {
	Allowed    bool
	Limit      int
	Remaining  int
	Reset      time.Time
	RetryAfter time.Duration
}

type Limiter interface {
	Allow(key string) *RateLimitInfo
	Stop()
}

type KeyFunc func(r *http.Request) string

type Config struct {
	KeyFunc KeyFunc
}

func DefaultKeyFunc(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return host
}

var NowFunc = time.Now
