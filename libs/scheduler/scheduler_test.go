package scheduler_test

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/AntonGudimov/todolist/libs/scheduler"
)

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSchedulerRunsJobsPeriodically(t *testing.T) {
	var runs atomic.Int32
	s := scheduler.NewScheduler([]scheduler.Job{
		{
			Name:     "counter",
			Interval: 10 * time.Millisecond,
			Run: func(ctx context.Context) error {
				runs.Add(1)
				return nil
			},
		},
	}, newTestLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.Run(ctx) }()

	time.Sleep(45 * time.Millisecond)
	cancel()
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatalf("unexpected shutdown error: %v", err)
	}

	final := runs.Load()
	if final < 2 {
		t.Fatalf("expected job to run at least twice, ran %d times", final)
	}
	time.Sleep(25 * time.Millisecond)
	if runs.Load() != final {
		t.Fatal("job kept running after shutdown")
	}
}

func TestSchedulerSupportsZeroJobs(t *testing.T) {
	s := scheduler.NewScheduler(nil, newTestLogger())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.Run(ctx) }()

	cancel()
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatalf("expected clean shutdown with zero jobs, got %v", err)
	}
}

func TestSchedulerShutdownIsIdempotent(t *testing.T) {
	s := scheduler.NewScheduler(nil, newTestLogger())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.Run(ctx) }()
	cancel()

	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Go(func() {
			if err := s.Shutdown(context.Background()); err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
	wg.Wait()
}

func TestSchedulerDrainsInFlightJobBeforeCancelling(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	jobCtxErr := make(chan error, 1)

	var startOnce sync.Once
	s := scheduler.NewScheduler([]scheduler.Job{
		{
			Name:     "slow",
			Interval: 10 * time.Millisecond,
			Run: func(ctx context.Context) error {
				startOnce.Do(func() { close(started) })
				select {
				case <-release:
					jobCtxErr <- ctx.Err()
					return nil
				case <-ctx.Done():
					jobCtxErr <- ctx.Err()
					return ctx.Err()
				}
			},
		},
	}, newTestLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.Run(ctx) }()
	<-started

	go func() {
		time.Sleep(20 * time.Millisecond)
		close(release)
	}()
	if err := s.Shutdown(context.Background()); err != nil {
		t.Fatalf("unexpected shutdown error: %v", err)
	}
	if err := <-jobCtxErr; err != nil {
		t.Fatalf("expected in-flight job to finish gracefully without cancellation, got %v", err)
	}
}

func TestSchedulerCancelsInFlightJobOnShutdownTimeout(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})

	s := scheduler.NewScheduler([]scheduler.Job{
		{
			Name:     "stuck",
			Interval: 10 * time.Millisecond,
			Run: func(ctx context.Context) error {
				close(started)
				<-ctx.Done()
				close(cancelled)
				return ctx.Err()
			},
		},
	}, newTestLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = s.Run(ctx) }()
	<-started

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer shutdownCancel()
	_ = s.Shutdown(shutdownCtx)

	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("expected in-flight job context to be cancelled on shutdown timeout")
	}
}
