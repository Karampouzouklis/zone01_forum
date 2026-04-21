package middleware_test

import (
	"testing"
	"time"

	"forum/internal/middleware"
)

func TestRateLimiter_WithinBurst(t *testing.T) {
	rl := middleware.NewRateLimiter(10, 5)

	for i := 0; i < 5; i++ {
		if !rl.AllowIP("1.2.3.4") {
			t.Fatalf("request %d should be allowed within burst", i+1)
		}
	}
}

func TestRateLimiter_ExceedBurst(t *testing.T) {
	rl := middleware.NewRateLimiter(0, 3) // rate=0 means no refill

	for i := 0; i < 3; i++ {
		rl.AllowIP("1.2.3.4")
	}
	if rl.AllowIP("1.2.3.4") {
		t.Error("request beyond burst should be denied")
	}
}

func TestRateLimiter_TokenRefill(t *testing.T) {
	rl := middleware.NewRateLimiter(100, 1) // 100 tokens/sec, burst=1

	rl.AllowIP("1.2.3.4") // exhaust
	if rl.AllowIP("1.2.3.4") {
		t.Error("second immediate request should be denied")
	}

	time.Sleep(20 * time.Millisecond) // wait for ~2 tokens to refill
	if !rl.AllowIP("1.2.3.4") {
		t.Error("after refill, request should be allowed")
	}
}

func TestRateLimiter_DifferentIPs(t *testing.T) {
	rl := middleware.NewRateLimiter(0, 1) // burst=1, no refill

	rl.AllowIP("1.1.1.1") // exhaust 1.1.1.1
	if !rl.AllowIP("2.2.2.2") {
		t.Error("different IP should have its own bucket")
	}
}
