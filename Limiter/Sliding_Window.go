// Package limiter provides rate limiting implementations.
package limiter

import (
	"container/list"
	"time"
)

type RateLimiter interface {
	Allow() bool
}

var _ RateLimiter = (*SlidingWindowLimiter)(nil)

type SlidingWindowLimiter struct {
	window int64
	limit  int
	logs   *list.List
}

func NewSlidingWindow(window int64, limit int) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		window: window,
		limit:  limit,
		logs:   list.New(),
	}
}

func (s *SlidingWindowLimiter) Allow() bool {
	now := time.Now()
	// delta := now.Unix() - s.window
	//	edgeTime := time.Unix(delta, 0)
	edgeTime := now.Add(-time.Duration(s.window) * time.Second)

	for s.logs.Len() > 0 {
		front := s.logs.Front()
		if front.Value.(time.Time).Before(edgeTime) {
			s.logs.Remove(front)
		} else {
			break
		}
	}

	if s.logs.Len() < s.limit {
		s.logs.PushBack(now)
		return true
	}
	return false
}
