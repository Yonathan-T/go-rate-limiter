package limiter

import "time"

type TokenBucketLimiter struct {
	tokens         float64
	capacity       float64
	refillRate     float64
	lastRefillTime time.Time
}

var _ RateLimiter = (*TokenBucketLimiter)(nil)

func NewTokenBucket(capacity float64, refillRate float64) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		tokens:         capacity,
		capacity:       capacity,
		refillRate:     refillRate,
		lastRefillTime: time.Now(),
	}
}
func (t *TokenBucketLimiter) Allow() bool {
	now := time.Now()
	timePassed := now.Sub(t.lastRefillTime).Seconds()
	newToken := timePassed * t.refillRate
	t.tokens += newToken

	if t.tokens > t.capacity {
		t.tokens = t.capacity
	}

	t.lastRefillTime = now

	if t.tokens >= 1.0 {
		t.tokens -= 1.0
		return true
	} else {
		return false
	}

}
