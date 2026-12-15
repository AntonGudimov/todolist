package logging

import (
	"context"
	"log/slog"
)

type contextKey string

const RequestIDKey contextKey = "request_id"

type ContextJsonHandler struct {
	slog.Handler
}

func (h *ContextJsonHandler) Handle(
	ctx context.Context,
	r slog.Record,
) error {
	requestID, _ := ctx.Value(RequestIDKey).(string)
	if requestID != "" {
		r.AddAttrs(slog.String(string(RequestIDKey), requestID))
	}
	return h.Handler.Handle(ctx, r)
}

func (h *ContextJsonHandler) WithAttrs(
	attrs []slog.Attr,
) slog.Handler {
	return &ContextJsonHandler{
		Handler: h.Handler.WithAttrs(attrs),
	}
}

func (h *ContextJsonHandler) WithGroup(
	name string,
) slog.Handler {
	return &ContextJsonHandler{
		Handler: h.Handler.WithGroup(name),
	}
}
