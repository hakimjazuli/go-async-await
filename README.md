# go-async-await

A tiny Go library that provides syntactic sugar for goroutines and channels, mimicking JavaScript's
`async/await/then` style.

⚠️Note:

- This library does not add any performance benefit compared to using `goroutines + channels`
  directly.
- It's purely a wrapper to reduce mental overhead when switching between Go and JavaScript
  `async models`.

---

## ✨Motivation

- Go's native concurrency `(go f() + <-ch)` is simple and powerful, but the syntax differs greately
  from JavaScript's `async/await/then`.
- For JS developers working in mixed stacks, constantly switching mental models can be tiring:
  - Fullstack projects (Go backend + JS frontend)
  - Desktop apps using [Wails](https://wails.io)
- This library provides a Promise-like API in Go, so you can write async code with a familiar flow.

---

## 📦Installation

```bash
go get github.com/hakimjazuli/go-async-await/goasyncawait@v0.3.0
```

---

## example

```go
package main

import (
	"context"
	"fmt"
	"time"

	. "github.com/hakimjazuli/go-async-await/goasyncawait"
)

func worker(id int, sleep time.Duration) (string, error) {
	fmt.Println("before sleep, id:", id, "sleep:", sleep)
	time.Sleep(sleep)
	fmt.Println("after sleep, id:", id, "sleep:", sleep)
	if id == 2 {
		return "", fmt.Errorf("worker %d failed", id)
	}
	return fmt.Sprintf("Worker %d finished after %v", id, sleep), nil
}

func runThenChainExample() {
	fmt.Println("\n=== 1. Async + .Then() Chain ===")

	a1 := Async(func() (string, error) { return worker(1, 3*time.Second) })
	a2 := Async(func() (string, error) { return worker(2, 1*time.Second) })
	a3 := Async(func() (string, error) { return worker(3, 2*time.Second) })

	chainedA1 := a1.Then(func(msg string, err error) (string, error) {
		if err != nil {
			return "", fmt.Errorf("chained1 caught error: %w", err)
		}
		return msg + " -> [Chained Modification 1]", nil
	})

	chainedA2 := a2.Then(func(msg string, err error) (string, error) {
		if err != nil {
			return "Fallback value for failed Worker 2", nil
		}
		return msg + " -> [Chained Modification 2]", nil
	})

	chainedA3 := a3.Then(func(msg string, err error) (string, error) {
		if err != nil {
			return "", fmt.Errorf("chained3 caught error: %w", err)
		}
		return msg + " -> [Chained Modification 3]", nil
	})

	fmt.Println("--- Main thread continues setup uninterrupted ---")

	msg, err := chainedA1.Await()
	fmt.Println("Final Chained 1 Result:", msg, "| Error:", err)

	msg, err = chainedA2.Await()
	fmt.Println("Final Chained 2 Result:", msg, "| Error:", err)

	msg, err = chainedA3.Await()
	fmt.Println("Final Chained 3 Result:", msg, "| Error:", err)
}

func runCancelableAsyncExample() {
	fmt.Println("\n=== 2. CancelableAsync Timeout / Cancellation ===")

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	slowTask := CancelableAsync(ctx, func() (string, error) {
		return worker(4, 2*time.Second)
	})

	msg, err := slowTask.Await()
	fmt.Println("CancelableAsync Result:", msg, "| Error:", err)
}

func runPromiseAllExample() {
	fmt.Println("\n=== 3. PromiseAll Assigning Outer Variables ===")

	var out1 string
	var out2 string
	var out3 string

	p1 := Async(func() (string, error) {
		return worker(10, 400*time.Millisecond)
	}).Then(func(msg string, err error) (string, error) {
		if err != nil {
			return "", err
		}
		out1 = msg
		return msg, nil
	})

	p2 := Async(func() (string, error) {
		return worker(2, 200*time.Millisecond) // intentionally fails to test fallback
	}).Then(func(msg string, err error) (string, error) {
		if err != nil {
			out2 = "Recovered fallback for worker 2"
			return out2, nil
		}
		out2 = msg
		return msg, nil
	})

	p3 := Async(func() (string, error) {
		return worker(30, 300*time.Second/1000)
	}).Then(func(msg string, err error) (string, error) {
		if err != nil {
			return "", err
		}
		out3 = msg
		return msg, nil
	})

	firstErr := AwaitPromiseAll([]*Promise[string]{p1, p2, p3})
	fmt.Println("PromiseAll Error:", firstErr)
	fmt.Println("Outer vars -> out1:", out1, "| out2:", out2, "| out3:", out3)
}

func main() {
	runThenChainExample()
	runCancelableAsyncExample()
	runPromiseAllExample()
}

```

or you can find it at this example:
https://github.com/hakimjazuli/go-async-await/blob/main/example/main.go

---

## 📖 API

- `Async[T any](f func() (T, error)) *Promise[T]`

  > - Launches the provided function in a new background goroutine.
  > - Automatically catches panics and converts them into errors.
  > - Returns a `*Promise[T]` that can be awaited or chained.

- `CancelableAsync[T any](ctx context.Context, f func() (T, error)) *Promise[T]`

  > - Launches `f` in a new goroutine while watching `ctx` cancellation.
  > - Resolves with `ctx.Err()` if `ctx` is canceled or times out before `f` completes, while still
  >   recovering panics from `f`.
  > - Returns a `*Promise[T]` matching `Async`.

- `(*Promise[T]) Await() (T, error)`

  > - Blocks the current goroutine until the asynchronous operation completes.
  > - Caches the results; subsequent calls return the cached value and error immediately without
  >   re-blocking.

- `(*Promise[T]) Then(callback func(T, error) (T, error)) *Promise[T]`

  > - Registers a callback to process the result or handle the error of the current promise.
  > - **Non-blocking:** Executes asynchronously in a new background goroutine, allowing immediate
  >   chaining (`.Then().Then()`).
  > - Returns a new `*Promise[T]` carrying the transformed outcome.

- `AwaitPromiseAll[T any](promises []*Promise[T]) error`

  > - Awaits multiple promises in parallel and returns only an `error` (no slice or promise return).
  > - Assign results into outer variables inside your promises or `.Then()` callbacks before
  >   calling.
  > - Returns the first non-nil error encountered, or `nil` if all promises succeed.

---

## ⚠️Notes

- This is syntactic sugar only. Under the hood, it's just goroutines + channels.

- No performance gain compared to idiomatic Go concurrency.

- Intended for developers who frequently switch between Go and JS async code and want a consistent
  mental model.

---

## 📝License

MIT

## 📌Version

Current stable release: v0.3.0

Install with:

```bash
go get github.com/hakimjazuli/go-async-await/goasyncawait@v0.3.0
```
