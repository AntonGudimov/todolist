package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/AntonGudimov/todolist/pkg/application"
	"github.com/AntonGudimov/todolist/pkg/closer"
	"github.com/AntonGudimov/todolist/pkg/httpserver"
	"github.com/AntonGudimov/todolist/pkg/httpserver/health"
	"github.com/AntonGudimov/todolist/pkg/logging"
	"github.com/AntonGudimov/todolist/pkg/scheduler"
	"github.com/AntonGudimov/todolist/services/todolist/internal/configs"
	transport "github.com/AntonGudimov/todolist/services/todolist/internal/transport/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	config, configErr := configs.NewConfig()
	if configErr != nil {
		log.Fatalf("Couldn't initialize config: %v", configErr)
	}
	logger, loggerErr := logging.GetLogger(config.Logger)
	if loggerErr != nil {
		log.Fatalf("Couldn't initialize logger: %v", loggerErr)
	}
	ctx, stop := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()
	cleanup := &closer.Cleanup{}

	dbPool, err := pgxpool.New(ctx, config.Database.GetURL())
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}
	cleanup.Add(func() error {
		logger.Info("Closing db pool", "component", "cleanup")
		dbPool.Close()
		return nil
	})

	healthHandler := health.NewHealthHandler()
	router := transport.NewRouter(logger, healthHandler)
	httpApp := httpserver.New(config.Host, router, logger, config.ShutdownTimeout/3)
	jobScheduler := scheduler.NewScheduler(nil, logger)

	components := []application.Component{
		httpApp, jobScheduler,
	}
	app := application.New(components, cleanup, logger, config.ShutdownTimeout)
	runErr := app.Run(ctx)
	if runErr != nil {
		logger.Error(runErr.Error())
	}
}
