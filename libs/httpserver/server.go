package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
)

type Server struct {
	logger *slog.Logger
	server *http.Server
}

func NewServer(
	config HostConfig,
	logger *slog.Logger,
	registerRoutes RouteRegistrar,
) *Server {
	return &Server{
		logger: logger.With(slog.String("component", "http server")),
		server: &http.Server{
			Addr:    config.GetUrl(),
			Handler: NewRouter(logger, registerRoutes).Handler(),
		},
	}
}

func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("starting up")
	err := s.server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down")
	return s.server.Shutdown(ctx)
}
