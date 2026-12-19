package usecase

import (
	"context"
	"fmt"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"log/slog"
	"strings"
	"time"
)

type RefreshTokenCleanup struct {
	uow    domain.UnitOfWork
	config configs.RefreshTokenCleanUpConfig
	logger *slog.Logger
}

func NewRefreshTokenCleanup(
	uow domain.UnitOfWork,
	config configs.RefreshTokenCleanUpConfig,
	logger *slog.Logger,
) *RefreshTokenCleanup {
	return &RefreshTokenCleanup{
		uow:    uow,
		config: config,
		logger: logger,
	}
}

func (rt *RefreshTokenCleanup) Execute(ctx context.Context) error {
	utcNow := time.Now().UTC()
	idsStr := make([]string, 0)
	for {
		ids, err := rt.uow.Auth().CleanupRefreshTokens(ctx, utcNow, rt.config.BatchSize)
		if err != nil {
			return fmt.Errorf("cleanup refresh tokens: %w", err)
		}
		if len(ids) == 0 {
			break
		}
		for _, id := range ids {
			idsStr = append(idsStr, id.String())
		}

	}
	rt.logger.LogAttrs(
		ctx,
		slog.LevelInfo,
		"Cleaned up refresh tokens",
		slog.Int("count", len(idsStr)),
		slog.String("ids", strings.Join(idsStr, ", ")),
	)
	return nil
}
