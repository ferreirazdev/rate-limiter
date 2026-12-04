package main

import (
	"fmt"
	"time"

	"github.com/ferreirazdev/ratelimit"
)

func main() {
	limiter := ratelimit.New(1, 5) // 1 request per second with a burst of 5
	start := time.Now()

	for i := 0; i < 10; i++ {
		ok := limiter.Allow()
		fmt.Printf("t=%.1fs  request %2d  allowed=%v\n", time.Since(start).Seconds(), i, ok)
		time.Sleep(200 * time.Millisecond)
	}
}
