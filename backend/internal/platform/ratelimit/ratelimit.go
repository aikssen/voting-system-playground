package ratelimit

import (
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type Limiter struct {
	mu       sync.Mutex
	limiters map[string]*entry
	burst    int
	refill   rate.Limit
}

type entry struct {
	lim  *rate.Limiter
	seen time.Time
}

func New(burst int, refillInterval time.Duration) *Limiter {
	refill := rate.Limit(float64(time.Second) / float64(refillInterval))
	return &Limiter{
		limiters: make(map[string]*entry),
		burst:    burst,
		refill:   refill,
	}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	e, ok := l.limiters[key]
	now := time.Now()
	if !ok || now.Sub(e.seen) > 10*time.Minute {
		e = &entry{lim: rate.NewLimiter(l.refill, l.burst), seen: now}
		l.limiters[key] = e
	}
	e.seen = now
	lim := e.lim
	l.mu.Unlock()
	return lim.Allow()
}

func ClientIP(r *http.Request) string {
	if h := r.Header.Get("X-Forwarded-For"); h != "" {
		return h
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
