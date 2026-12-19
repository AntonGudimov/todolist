package closer

import (
	"context"
	"errors"
	"slices"
	"sync"
)

type CloserFunc func() error

type Cleanup struct {
	mutex   sync.Mutex
	closers []CloserFunc
}

func (c *Cleanup) Add(closerFn CloserFunc) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.closers = append(c.closers, closerFn)
}

func (c *Cleanup) Close(ctx context.Context) error {
	c.mutex.Lock()
	closers := c.closers
	c.closers = nil
	c.mutex.Unlock()

	errs := make([]error, len(closers))
	done := make(chan struct{})

	go func() {
		var wg sync.WaitGroup
		for i, closerFn := range slices.Backward(closers) {
			wg.Go(func() {
				errs[i] = closerFn()
			})
		}
		wg.Wait()
		close(done)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return errors.Join(errs...)
	}
}
