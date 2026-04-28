package main

import (
	limiter "limiter/Limiter"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"sync"
)

type LimiterFactory func() limiter.RateLimiter

type IPLimiterManager struct {
	limiters map[string]limiter.RateLimiter
	mu       sync.RWMutex
	factory  LimiterFactory
}

func NewIPLimiterManager(factory LimiterFactory) *IPLimiterManager {
	return &IPLimiterManager{
		limiters: make(map[string]limiter.RateLimiter),
		factory:  factory,
	}
}

func (i *IPLimiterManager) GetLimiter(ip string) limiter.RateLimiter {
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

	lim = i.factory()
	//lim = limiter.NewSlidingWindow(i.window, i.limit)
	//lim = limiter.NewTokenBucket(i.capacity, i.rate)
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

func RateLimiterMiddleware(next http.Handler, ipLimiter *IPLimiterManager) http.Handler {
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
	if len(os.Args) < 4 {
		log.Fatal("Usage: go run main.go <function> <param1> <param2>")
	}
	algo := os.Args[1]
	param1, _ := strconv.ParseInt(os.Args[2], 10, 64)
	param2, _ := strconv.ParseInt(os.Args[3], 10, 64)

	var factory LimiterFactory

	switch algo {
	case "tokenBucket":

		factory = func() limiter.RateLimiter {
			return limiter.NewTokenBucket(float64(param1), float64(param2))
		}
	case "slidingWindow":
		factory = func() limiter.RateLimiter {
			return limiter.NewSlidingWindow(param1, int(param2))
		}
	default:
		log.Fatal("Algorithm Not implemted yet", algo)
	}
	ipLimiter := NewIPLimiterManager(factory)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("Hey there\n"))
	})

	handler := RateLimiterMiddleware(mux, ipLimiter)

	log.Println("Server starting on http://127.0.0.1:8080")
	err := http.ListenAndServe("127.0.0.1:8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
