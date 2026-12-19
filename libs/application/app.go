package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/AntonGudimov/todolist/libs/closer"
)

type App struct {
	logger          *slog.Logger
	components      []Component
	cleanup         *closer.Cleanup
	shutdownTimeout time.Duration
}

func New(
	components []Component,
	cleanup *closer.Cleanup,
	logger *slog.Logger,
	shutdownTimeout time.Duration,
) *App {
	return &App{
		components:      components,
		cleanup:         cleanup,
		logger:          logger,
		shutdownTimeout: shutdownTimeout,
	}
}

func (a *App) Run(parentCtx context.Context) error {
	a.logger.Info("starting up application")
	runCtx, runCancel := context.WithCancel(context.Background())
	defer runCancel()

	errCh := make(chan error, len(a.components))
	var wg sync.WaitGroup
	for _, component := range a.components {
		wg.Go(func() {
			if err := component.Run(runCtx); err != nil {
				errCh <- err
			}
		})
	}

	var runtimeErr error
	select {
	case <-parentCtx.Done():
		a.logger.Info("received shutdown request")
	case err := <-errCh:
		runtimeErr = err
	}

	a.logger.Info("shutting down application")
	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(), a.shutdownTimeout,
	)
	defer shutdownCancel()

	shutdownErr := a.shutdownComponents(shutdownCtx)
	runCancel()

	runDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(runDone)
	}()

	select {
	case <-runDone:
		close(errCh)
		for err := range errCh {
			runtimeErr = errors.Join(runtimeErr, err)
		}

		var cleanupErr error
		if err := a.cleanup.Close(shutdownCtx); err != nil {
			cleanupErr = fmt.Errorf("close dependencies: %w", err)
		}
		return errors.Join(runtimeErr, shutdownErr, cleanupErr)
	case <-shutdownCtx.Done():
		return errors.Join(
			runtimeErr,
			shutdownErr,
			fmt.Errorf("waiting for components to stop exceeded context deadline: %w", shutdownCtx.Err()),
		)
	}
}

func (a *App) shutdownComponents(ctx context.Context) error {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var shutdownErr error

	for _, component := range a.components {
		wg.Go(func() {
			if err := component.Shutdown(ctx); err != nil {
				mu.Lock()
				shutdownErr = errors.Join(shutdownErr, err)
				mu.Unlock()
			}
		})
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return shutdownErr
	case <-ctx.Done():
		mu.Lock()
		defer mu.Unlock()
		return errors.Join(
			shutdownErr,
			fmt.Errorf("shutting down components exceeded context deadline: %w", ctx.Err()),
		)
	}
}
