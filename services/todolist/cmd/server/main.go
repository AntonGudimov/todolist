package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/AntonGudimov/todolist/libs/application"
	"github.com/AntonGudimov/todolist/libs/closer"
	"github.com/AntonGudimov/todolist/libs/httpserver"
	"github.com/AntonGudimov/todolist/libs/logging"
	"github.com/AntonGudimov/todolist/libs/scheduler"
	"github.com/AntonGudimov/todolist/services/todolist/internal/configs"
	"github.com/AntonGudimov/todolist/services/todolist/internal/transport/http/ping"

	"github.com/gin-gonic/gin"
)

func main() {
	config, configErr := configs.NewConfig()
	if configErr != nil {
		log.Fatalf("Couldn't initialize config: %v", configErr)
	}
	logger := logging.New(config.Logger)

	ctx, stop := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()

	cleanup := &closer.Cleanup{}
	pingHandler := ping.NewPingHandler()

	httpApp := httpserver.NewServer(
		config.Host,
		logger,
		func(router *gin.Engine) {
			router.GET("/ping", pingHandler.Ping)
		},
		config.ShutdownTimeout/3,
	)
	sched := scheduler.NewScheduler(nil, logger)

	app := application.New(
		[]application.Component{httpApp, sched},
		cleanup,
		logger,
		config.ShutdownTimeout,
	)
	if runErr := app.Run(ctx); runErr != nil {
		logger.Error(runErr.Error())
	}
}
