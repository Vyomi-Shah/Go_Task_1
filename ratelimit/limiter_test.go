package ratelimit

import (
	"testing"
	"time"
)

func TestTokenBucketAllowsBurstThenLimits(t *testing.T) {
	limiter := NewTokenBucket(2, 1)
	if !limiter.Allow("client-a") || !limiter.Allow("client-a") {
		t.Fatal("first two requests should be allowed")
	}
	if limiter.Allow("client-a") {
		t.Fatal("third request should be limited")
	}
}

func TestSlidingWindowSeparatesKeys(t *testing.T) {
	limiter := NewSlidingWindow(1, time.Minute)
	if allowed, _ := limiter.Allow("ip-a|/tasks"); !allowed {
		t.Fatal("first request should be allowed")
	}
	if allowed, _ := limiter.Allow("ip-a|/tasks"); allowed {
		t.Fatal("second request should be limited")
	}
	if allowed, _ := limiter.Allow("ip-b|/tasks"); !allowed {
		t.Fatal("a different IP should have a separate limit")
	}
}
