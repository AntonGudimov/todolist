package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

func New(config Config) *slog.Logger {
	return slog.New(NewHandler(os.Stdout, config.Level))
}

func NewHandler(w io.Writer, level string) slog.Handler {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}
	return &ContextHandler{Handler: slog.NewJSONHandler(w, opts)}
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
