package proxy

import (
	"net/http"
	"sync"
	"time"
)

type IPInfo struct {
	tokens     float64
	lastUpdate time.Time
}

type RateLimiter struct {
	ips    map[string]*IPInfo
	mu     sync.Mutex
	rate   float64
  burst  float64
}

func NewRateLimiter(rate, burst float64) *RateLimiter {
	rl := &RateLimiter{
		ips:   make(map[string]*IPInfo),
		rate:  rate,
		burst: burst,
	}
	
	return rl
}

func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	info, exists := rl.ips[ip]
	if !exists {
		rl.ips[ip] = &IPInfo{
			tokens:     rl.burst - 1,
			lastUpdate: now,
		}
		return true
	}

	duration := now.Sub(info.lastUpdate).Seconds()
	info.tokens += duration * rl.rate
	if info.tokens > rl.burst {
		info.tokens = rl.burst
	}
	info.lastUpdate = now

	if info.tokens >= 1 {
		info.tokens--
		return true
	}

	return false
}

func RateLimitMiddleware(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr

			if !rl.Allow(ip) {
				http.Error(w, "Muitas requisições (Rate Limit Exceeded)", http.StatusTooManyRequests)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}
