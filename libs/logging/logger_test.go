package logging_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/AntonGudimov/todolist/libs/logging"
)

func TestLoggerFiltersByLevel(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(logging.NewHandler(&buf, "warn"))

	logger.Info("hidden")
	logger.Error("visible")

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("expected valid JSON log, got %q: %v", buf.String(), err)
	}
	if record["msg"] != "visible" || record["level"] != "ERROR" {
		t.Fatalf("unexpected log record: %v", record)
	}
}

func TestLoggerAddsRequestIDFromContext(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(logging.NewHandler(&buf, "info"))
	ctx := logging.WithRequestID(context.Background(), "req-123")

	logger.InfoContext(ctx, "handled")

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("expected valid JSON log, got %q: %v", buf.String(), err)
	}
	if record["request_id"] != "req-123" {
		t.Fatalf("expected request_id=req-123, got %v", record)
	}
}

func TestLoggerOmitsRequestIDWhenAbsent(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(logging.NewHandler(&buf, "info"))

	logger.Info("no request")

	var record map[string]any
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatalf("expected valid JSON log, got %q: %v", buf.String(), err)
	}
	if _, ok := record["request_id"]; ok {
		t.Fatalf("expected no request_id key, got %v", record)
	}
	if got := logging.RequestIDFromContext(context.Background()); got != "" {
		t.Fatalf("expected empty request ID, got %q", got)
	}
}
