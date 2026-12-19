package closer_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AntonGudimov/todolist/libs/closer"
)

func TestCleanupCloseRunsClosersInLIFOOrder(t *testing.T) {
	cleanup := &closer.Cleanup{}
	secondStarted := make(chan struct{})
	thirdStarted := make(chan struct{})

	cleanup.Add(func() error {
		<-secondStarted
		return nil
	})
	cleanup.Add(func() error {
		close(secondStarted)
		<-thirdStarted
		return nil
	})
	cleanup.Add(func() error {
		close(thirdStarted)
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := cleanup.Close(ctx); err != nil {
		t.Fatalf("expected LIFO concurrent closers to complete, got %v", err)
	}
}

func TestCleanupCloseCollectsConcurrentErrorsWithoutRace(t *testing.T) {
	cleanup := &closer.Cleanup{}
	errFirst := errors.New("first")
	errSecond := errors.New("second")

	for i := 0; i < 20; i++ {
		cleanup.Add(func() error { return errFirst })
		cleanup.Add(func() error { return errSecond })
	}

	err := cleanup.Close(context.Background())
	if !errors.Is(err, errFirst) || !errors.Is(err, errSecond) {
		t.Fatalf("expected joined errors, got %v", err)
	}
}

func TestCleanupCloseRespectsCancelledContext(t *testing.T) {
	cleanup := &closer.Cleanup{}
	cleanup.Add(func() error {
		time.Sleep(200 * time.Millisecond)
		return nil
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	if err := cleanup.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context deadline exceeded, got %v", err)
	}
}

func TestCleanupCloseIsIdempotent(t *testing.T) {
	cleanup := &closer.Cleanup{}
	var mu sync.Mutex
	calls := 0
	cleanup.Add(func() error {
		mu.Lock()
		defer mu.Unlock()
		calls++
		return nil
	})

	if err := cleanup.Close(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := cleanup.Close(context.Background()); err != nil {
		t.Fatalf("unexpected error on second close: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected closer to run once, ran %d times", calls)
	}
}
