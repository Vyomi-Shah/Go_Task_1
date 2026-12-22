package ratelimit

import (
	"math"
	"sync"
	"time"
)

type SlidingWindow struct {
	mu       sync.Mutex
	requests map[string][]time.Time
	limit    int
	window   time.Duration
	now      func() time.Time
}

func NewSlidingWindow(limit int, window time.Duration) *SlidingWindow {
	if limit < 1 {
		limit = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &SlidingWindow{
		requests: make(map[string][]time.Time),
		limit:    limit,
		window:   window,
		now:      time.Now,
	}
}

func (l *SlidingWindow) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)
	previous := l.requests[key]
	active := previous[:0]
	for _, requestTime := range previous {
		if requestTime.After(cutoff) {
			active = append(active, requestTime)
		}
	}

	if len(active) >= l.limit {
		wait := l.window - now.Sub(active[0])
		l.requests[key] = active
		return false, time.Duration(math.Ceil(float64(wait)/float64(time.Second))) * time.Second
	}

	l.requests[key] = append(active, now)
	return true, 0
}
