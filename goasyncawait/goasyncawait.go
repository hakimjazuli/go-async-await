package goasyncawait

import (
	"context"
	"fmt"
	"sync"
)

// Result is a generic container that holds either:
// - a successful value of type T
// - or an error if the computation failed
type Result[T any] struct {
	val T     // the actual value returned
	err error // any error encountered during execution
}

// Promise represents an asynchronous computation.
// It wraps a channel that delivers a Result[T] once the goroutine finishes.
// It also caches the result so multiple Await calls don’t re-block.
type Promise[T any] struct {
	ch     <-chan Result[T] // channel carrying the result from the goroutine
	once   sync.Once        // ensures Await consumes from ch and caches once
	result Result[T]        // cached result after first Await
}

// Await blocks until the goroutine sends a value into the channel.
// On first call, it consumes from the channel and caches the result.
// On subsequent calls, it returns the cached result immediately.
func (p *Promise[T]) Await() (T, error) {
	if p == nil {
		var zero T
		return zero, fmt.Errorf("promise is nil")
	}
	p.once.Do(func() {
		p.result = <-p.ch
	})
	return p.result.val, p.result.err
}

// Then registers a callback to be executed once the current Promise resolves.
// It executes the callback in a non-blocking, asynchronous manner and returns
// a new Promise containing the transformed result.
func (p *Promise[T]) Then(callback func(T, error) (T, error)) *Promise[T] {
	// We use Async to immediately return a new Promise without blocking the caller.
	return Async(func() (T, error) {
		// Await the current promise's resolution (this happens inside the background goroutine)
		val, err := p.Await()

		// Pass the results to your callback function and return its outcomes
		return callback(val, err)
	})
}

// Async launches the provided function in a new goroutine.
// The function must return (T, error).
// Async captures panics and converts them into an error Result.
// It returns a Promise[T] that can be awaited later.
func Async[T any](f func() (T, error)) *Promise[T] {
	return CancelableAsync(context.Background(), f)
}

// CancelableAsync launches f in a new goroutine while respecting ctx cancellation.
// If ctx is canceled before f finishes, the returned promise resolves with ctx.Err()
// (while still recovering panics from f so it never crashes the process).
func CancelableAsync[T any](ctx context.Context, f func() (T, error)) *Promise[T] {
	if ctx == nil {
		ctx = context.Background()
	}

	ch := make(chan Result[T], 1) // buffered channel to hold one result
	go func() {
		done := make(chan Result[T], 1)

		go func() {
			// Recover from panic and send it as an error
			defer func() {
				if rec := recover(); rec != nil {
					var zero T
					done <- Result[T]{val: zero, err: fmt.Errorf("panic: %v", rec)}
				}
			}()
			// Execute the function and send its result
			val, err := f()
			done <- Result[T]{val: val, err: err}
		}()

		select {
		case res := <-done:
			ch <- res
		case <-ctx.Done():
			var zero T
			ch <- Result[T]{val: zero, err: ctx.Err()}
		}
	}()

	// Return a Promise wrapping the channel
	return &Promise[T]{ch: ch}
}

// AwaitPromiseAll awaits multiple promises in parallel and returns only an error.
// Assign results into outer variables inside each promise/callback before calling.
func AwaitPromiseAll[T any](promises []*Promise[T]) error {
	if len(promises) == 0 {
		return nil
	}

	errCh := make(chan error, len(promises))
	for i, p := range promises {
		go func(idx int, pr *Promise[T]) {
			defer func() {
				if rec := recover(); rec != nil {
					errCh <- fmt.Errorf("panic at promise %d: %v", idx, rec)
				}
			}()
			if pr == nil {
				errCh <- fmt.Errorf("promise at index %d is nil", idx)
				return
			}
			_, err := pr.Await()
			errCh <- err
		}(i, p)
	}

	var firstErr error
	for range promises {
		if err := <-errCh; err != nil && firstErr == nil {
			firstErr = err
		}
	}

	return firstErr
}
