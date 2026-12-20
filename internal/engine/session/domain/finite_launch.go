package domain

import (
	"context"

	budget "github.com/donvargax/itos-container/internal/engine/budget/domain"
)

// Keep connection state alive until the actual operation returns, even when a
// socket identity syscall ignores cancellation. Only the controller wait ends;
// a late result cannot re-enter launch, and a late attachment must be closed.
func connectionAcquire[T any](ctx context.Context, gate chan struct{}, name string, fn func(context.Context) T, discard func(T)) (T, error) {
	return budget.Acquire(ctx, name, func(call context.Context) T {
		<-gate
		defer func() { gate <- struct{}{} }()
		// A queued operation can acquire the gate after cancellation or Close.
		// It must not access the adapter or retry a mutation in that case.
		if budget.Cause(call) != nil {
			var zero T
			return zero
		}
		return fn(call)
	}, discard)
}

func connectionCall[T any](ctx context.Context, gate chan struct{}, name string, fn func(context.Context) T) (T, error) {
	return connectionAcquire(ctx, gate, name, fn, func(T) {})
}

func (c finiteConnection) Close() {
	select {
	case <-c.gate:
		c.RunConnection.Close()
		c.gate <- struct{}{}
	default:
		go func() { <-c.gate; c.RunConnection.Close(); c.gate <- struct{}{} }()
	}
}
