package application_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/AntonGudimov/todolist/libs/application"
	"github.com/AntonGudimov/todolist/libs/closer"
)

type fakeComponent struct {
	mu           sync.Mutex
	started      bool
	shutDown     bool
	runExited    bool
	shutdownCh   chan struct{}
	runErr       error
	shutdownErr  error
	hangShutdown bool
	onShutdown   func()
}

func (f *fakeComponent) Run(ctx context.Context) error {
	f.mu.Lock()
	f.started = true
	f.mu.Unlock()
	if f.runErr != nil {
		f.mu.Lock()
		f.runExited = true
		f.mu.Unlock()
		return f.runErr
	}
	<-ctx.Done()
	f.mu.Lock()
	f.runExited = true
	f.mu.Unlock()
	return f.runErr
}

func (f *fakeComponent) Shutdown(ctx context.Context) error {
	if f.onShutdown != nil {
		f.onShutdown()
	}
	if f.hangShutdown {
		<-ctx.Done()
		return ctx.Err()
	}
	f.mu.Lock()
	f.shutDown = true
	f.mu.Unlock()
	if f.shutdownCh != nil {
		close(f.shutdownCh)
	}
	return f.shutdownErr
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestAppRunShutsDownAllComponentsAndClosesDependencies(t *testing.T) {
	cleanup := &closer.Cleanup{}
	var closeCalled bool
	var mu sync.Mutex

	c1 := &fakeComponent{shutdownCh: make(chan struct{})}
	c2 := &fakeComponent{}
	c2.onShutdown = func() {
		// c2 waits until c1 has shut down before finishing.
		<-c1.shutdownCh
	}

	cleanup.Add(func() error {
		mu.Lock()
		defer mu.Unlock()
		if !c1.runExited || !c2.runExited {
			t.Error("dependencies closed before component Run loops exited")
		}
		closeCalled = true
		return nil
	})

	app := application.New(
		[]application.Component{c1, c2},
		cleanup,
		newTestLogger(),
		time.Second,
	)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx) }()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("app did not shut down in time")
	}

	mu.Lock()
	defer mu.Unlock()
	if !closeCalled {
		t.Fatal("expected cleanup closer to run")
	}
}

func TestAppRunShutsDownWhenComponentFails(t *testing.T) {
	expectedErr := errors.New("component crashed")
	c1 := &fakeComponent{}
	c2 := &fakeComponent{runErr: expectedErr}

	app := application.New(
		[]application.Component{c1, c2},
		&closer.Cleanup{},
		newTestLogger(),
		time.Second,
	)

	err := app.Run(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected component error, got %v", err)
	}
	if !c1.shutDown {
		t.Fatal("expected healthy component to be shut down after peer failure")
	}
}

func TestAppRunTimesOutWhenShutdownHangs(t *testing.T) {
	hanging := &fakeComponent{hangShutdown: true}
	app := application.New(
		[]application.Component{hanging},
		&closer.Cleanup{},
		newTestLogger(),
		50*time.Millisecond,
	)

	ctx, cancel := context.WithCancel(context.Background())
	time.Sleep(10 * time.Millisecond)
	cancel()

	start := time.Now()
	err := app.Run(ctx)
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	if time.Since(start) > time.Second {
		t.Fatalf("shutdown took too long: %v", time.Since(start))
	}
}

func TestAppRunJoinsShutdownAndCleanupErrors(t *testing.T) {
	shutdownErr := errors.New("shutdown failed")
	cleanupErr := errors.New("cleanup failed")
	c1 := &fakeComponent{shutdownErr: shutdownErr}

	cleanup := &closer.Cleanup{}
	cleanup.Add(func() error { return cleanupErr })

	app := application.New(
		[]application.Component{c1},
		cleanup,
		newTestLogger(),
		time.Second,
	)

	ctx, cancel := context.WithCancel(context.Background())
	time.Sleep(10 * time.Millisecond)
	cancel()

	err := app.Run(ctx)
	if !errors.Is(err, shutdownErr) || !errors.Is(err, cleanupErr) {
		t.Fatalf("expected joined shutdown and cleanup errors, got %v", err)
	}
}
