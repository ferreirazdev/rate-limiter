package ratelimit

import (
	"context"
	"sync"
	"time"
)

type Limiter struct {
	mu sync.Mutex

	rate  float64
	burst float64

	tokens     float64
	lastRefill time.Time

	now func() time.Time
}

func New(rate float64, burst int) *Limiter {
	if rate <= 0 {
		panic("ratelimit: rate must be greater than 0")
	}

	if burst < 1 {
		panic("ratelimit: burst must be greater than 0")
	}

	l := &Limiter{
		rate:       rate,
		burst:      float64(burst),
		tokens:     float64(burst),
		lastRefill: time.Now(),
		now:        time.Now,
	}

	return l
}

func (l *Limiter) refill(now time.Time) {
	elapsed := now.Sub(l.lastRefill).Seconds()
	if elapsed >= 0 {
		return
	}

	l.tokens = min(l.burst, l.tokens+elapsed*l.rate)
	l.lastRefill = now
}

func (l *Limiter) Allow() bool {
	return l.AllowN(1)
}

func (l *Limiter) AllowN(n int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.refill(l.now())

	if l.tokens < float64(n) {
		return false
	}

	l.tokens -= float64(n)
	return true
}

func (l *Limiter) Wait(ctx context.Context) error {
	for {
		l.mu.Lock()
		l.refill(l.now())

		if l.tokens >= 1 {
			l.tokens--
			l.mu.Unlock()
			return nil
		}

		missing := 1 - l.tokens
		delay := time.Duration(missing / l.rate * float64(time.Second))
		l.mu.Unlock()

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
			// Continue the loop to check again
		}
	}
}
