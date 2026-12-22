package ratelimit

import (
	"math"
	"sync"
	"time"
)

type bucket struct {
	tokens     float64
	lastFilled time.Time
}

type TokenBucket struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	capacity float64
	refill   float64
	now      func() time.Time
}

func NewTokenBucket(capacity int, refillPerSecond float64) *TokenBucket {
	if capacity < 1 {
		capacity = 1
	}
	if refillPerSecond <= 0 {
		refillPerSecond = 1
	}
	return &TokenBucket{
		buckets:  make(map[string]*bucket),
		capacity: float64(capacity),
		refill:   refillPerSecond,
		now:      time.Now,
	}
}

func (l *TokenBucket) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	client, exists := l.buckets[key]
	if !exists {
		client = &bucket{tokens: l.capacity, lastFilled: now}
		l.buckets[key] = client
	}

	elapsed := now.Sub(client.lastFilled).Seconds()
	client.tokens = math.Min(l.capacity, client.tokens+elapsed*l.refill)
	client.lastFilled = now
	if client.tokens < 1 {
		return false
	}
	client.tokens--
	return true
}
