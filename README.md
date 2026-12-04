# ratelimit

A small, dependency-free rate limiter for Go.

It currently implements the **token bucket** algorithm. The other main rate limiting algorithms are on the [Roadmap](#roadmap).

> ⚠️ **Status: work in progress.** The API may change before `v1.0.0`. See the [Roadmap](#roadmap).

## Features

- **Token bucket algorithm** with configurable rate and burst
- **Non-blocking** check with `Allow` / `AllowN`
- **Blocking** wait with `Wait(ctx)` that respects context cancellation and timeouts
- **Safe for concurrent use** by many goroutines
- **Lazy refill**: no background goroutines or tickers, so there is nothing to start, stop or leak
- **Zero dependencies**: standard library only

## Installation

```sh
go get github.com/ferreirazdev/ratelimit
```

Requires Go 1.21 or newer.

## Quick start

### Reject when over the limit (`Allow`)

Use this when the caller should be refused right away, for example an HTTP handler that returns `429 Too Many Requests`.

```go
package main

import (
	"fmt"

	"github.com/ferreirazdev/ratelimit"
)

func main() {
	// 2 events per second, with bursts of up to 5.
	limiter := ratelimit.New(2, 5)

	for i := 1; i <= 7; i++ {
		fmt.Printf("request %d allowed=%v\n", i, limiter.Allow())
	}
	// The first 5 are allowed (burst), the rest are denied
	// until tokens refill.
}
```

### Wait for a token (`Wait`)

Use this when the work should be slowed down rather than dropped, for example a worker calling a third-party API.

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
defer cancel()

if err := limiter.Wait(ctx); err != nil {
	// The context was cancelled or the deadline was reached first.
	return err
}
callExternalAPI()
```

### Weighted requests (`AllowN`)

An expensive operation can cost more than one token:

```go
if !limiter.AllowN(5) {
	// not enough tokens for this heavy request
}
```

## How it works

The limiter models a **bucket** that holds up to `burst` tokens and refills at `rate` tokens per second.

- Every event takes one token (or `n` tokens with `AllowN`).
- If the bucket has enough tokens, the event is allowed. Otherwise it is denied (`Allow`) or waits (`Wait`).
- Short spikes up to `burst` are allowed. Over time, throughput can never exceed `rate` per second.

Tokens are **not** added by a background ticker. Each call computes how many tokens were earned since the last call:

```
tokens = min(burst, tokens + elapsedSeconds * rate)
```

So the limiter's whole state is two values: the current token count and the time of the last refill.

## API

| Function | Description |
|---|---|
| `New(rate float64, burst int) *Limiter` | Creates a limiter with a full bucket. Panics if `rate <= 0` or `burst < 1`. |
| `(*Limiter) Allow() bool` | Reports whether one event may happen now, and consumes a token if so. |
| `(*Limiter) AllowN(n int) bool` | Same as `Allow`, for `n` tokens at once. |
| `(*Limiter) Wait(ctx context.Context) error` | Blocks until a token is available or `ctx` is done. |

## Running the demo

```sh
go run ./cmd/demo
```

## Roadmap

- [x] Token bucket core (`New`, `Allow`, `AllowN`)
- [x] Blocking `Wait(ctx)`
- [ ] Unit tests with a fake clock, the race detector and benchmarks
- [ ] Per-key limiting (per IP, user or API key) with cleanup of idle keys
- [ ] `net/http` middleware (`429` status, `Retry-After` and `X-RateLimit-*` headers)
- [ ] Common `Limiter` interface, so algorithms are interchangeable
- [ ] Support for the main rate limiting algorithms:
  - [x] Token bucket
  - [ ] Leaky bucket
  - [ ] Fixed window counter
  - [ ] Sliding window log
  - [ ] Sliding window counter
  - [ ] GCRA (Generic Cell Rate Algorithm)
- [ ] Guide comparing the algorithms (when to use each one)
- [ ] Optional distributed backend (Redis)
- [ ] Runnable examples on pkg.go.dev
- [ ] License and first tagged release (`v0.1.0`)

## Contributing

Issues and pull requests are welcome. Before opening a pull request, please run:

```sh
go vet ./...
go test -race ./...
```
