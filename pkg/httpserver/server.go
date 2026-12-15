package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Config struct {
	HostName string `env:"HOST_NAME"`
	HostPort int    `env:"HOST_PORT"`
}

func (c *Config) GetURL() string {
	return fmt.Sprintf(
		"%v:%v",
		c.HostName,
		c.HostPort,
	)
}

type App struct {
	logger          *slog.Logger
	server          *http.Server
	shutdownTimeout time.Duration
}

func New(
	config Config,
	handler http.Handler,
	logger *slog.Logger,
	shutdownTimeout time.Duration,
) *App {
	return &App{
		logger: logger.With(slog.String("component", "http server")),
		server: &http.Server{
			Addr:    config.GetURL(),
			Handler: handler,
		},
		shutdownTimeout: shutdownTimeout,
	}
}

func (app *App) Run(ctx context.Context) error {
	app.logger.Info("starting up")
	err := app.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return err
}

func (app *App) Shutdown(ctx context.Context) error {
	app.logger.Info("shutting down")
	return app.server.Shutdown(ctx)
}
