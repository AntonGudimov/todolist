package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type Job struct {
	Name     string
	Interval time.Duration
	Run      func(context.Context) error
}

type Scheduler struct {
	jobs             []Job
	logger           *slog.Logger
	stopSchedulingCh chan struct{}
	stopOnce         sync.Once
	done             chan struct{}
	executionCtx     context.Context
	executionCancel  context.CancelFunc
}

func NewScheduler(jobs []Job, logger *slog.Logger) *Scheduler {
	executionCtx, executionCancel := context.WithCancel(context.Background())
	return &Scheduler{
		jobs:             jobs,
		logger:           logger.With(slog.String("component", "scheduler")),
		stopSchedulingCh: make(chan struct{}),
		done:             make(chan struct{}),
		executionCtx:     executionCtx,
		executionCancel:  executionCancel,
	}
}

func (s *Scheduler) Run(parentCtx context.Context) error {
	s.logger.Info("starting up")

	var wg sync.WaitGroup
	for _, job := range s.jobs {
		wg.Go(func() {
			s.runJob(job)
		})
	}
	go func() {
		wg.Wait()
		close(s.done)
	}()

	select {
	case <-parentCtx.Done():
		return nil
	case <-s.done:
		return nil
	}
}

func (s *Scheduler) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down")
	s.stopOnce.Do(func() {
		close(s.stopSchedulingCh)
	})

	select {
	case <-s.done:
		s.executionCancel()
		s.logger.Info("successfully shut down jobs")
		return nil
	case <-ctx.Done():
		s.executionCancel()
		s.logger.Error("shutting down jobs exceeded context deadline")
		return ctx.Err()
	}
}

func (s *Scheduler) runJob(job Job) {
	ticker := time.NewTicker(job.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopSchedulingCh:
			return

		case <-s.executionCtx.Done():
			return

		case <-ticker.C:
			if err := job.Run(s.executionCtx); err != nil {
				s.logger.Error("job failed", "job", job.Name, "error", err)
			} else {
				s.logger.Info("job succeeded", "job", job.Name)
			}
		}
	}
}
