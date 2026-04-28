package main

import (
	limiter "limiter/Limiter"
	"log"
	"net"
	"net/http"
	"sync"
)

type IPRateLimiter struct {
	limiters map[string]limiter.RateLimiter
	mu       sync.RWMutex
	window   int64
	limit    int
}

func NewIPRateLimiter(window int64, limit int) *IPRateLimiter {
	return &IPRateLimiter{
		limiters: make(map[string]limiter.RateLimiter),
		window:   window,
		limit:    limit,
	}
}
func (i *IPRateLimiter) Reset() {
	i.mu.Lock()
	defer i.mu.Unlock()

	i.limiters = make(map[string]limiter.RateLimiter)
}
func (i *IPRateLimiter) GetLimiter(ip string) limiter.RateLimiter {
	i.mu.RLock()
	lim, exists := i.limiters[ip]
	i.mu.RUnlock()

	if exists {
		return lim
	}

	i.mu.Lock()
	defer i.mu.Unlock()

	if lim, exists := i.limiters[ip]; exists {
		return lim
	}

	lim = limiter.NewSlidingWindow(i.window, i.limit)
	i.limiters[ip] = lim

	return lim
}

func getClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		log.Println(err)
	}
	return host
}

func RateLimiterMiddleware(next http.Handler, ipLimiter *IPRateLimiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)
		limiter := ipLimiter.GetLimiter(ip)

		if !limiter.Allow() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("Hey there\n"))
	})

	ipLimiter := NewIPRateLimiter(1, 3)
	handler := RateLimiterMiddleware(mux, ipLimiter)

	log.Println("Server starting on http://127.0.0.1:8080")
	err := http.ListenAndServe("127.0.0.1:8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
