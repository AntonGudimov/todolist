package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"todolist/internal/configs"
	"todolist/internal/domain"
)

type PasswordResetCleanup struct {
	uow    domain.UnitOfWork
	config configs.PasswordResetTokenCleanUpConfig
	logger *slog.Logger
}

func NewPasswordResetCleanup(
	uow domain.UnitOfWork,
	config configs.PasswordResetTokenCleanUpConfig,
	logger *slog.Logger,
) *PasswordResetCleanup {
	return &PasswordResetCleanup{
		uow:    uow,
		config: config,
		logger: logger,
	}
}

func (prt *PasswordResetCleanup) Execute(ctx context.Context) error {
	utcNow := time.Now().UTC()
	idsStr := make([]string, 0)
	for {
		ids, err := prt.uow.Auth().CleanupPasswordResetTokens(ctx, utcNow, prt.config.BatchSize)
		if err != nil {
			return fmt.Errorf("cleanup password reset tokens: %w", err)
		}
		if len(ids) == 0 {
			break
		}
		for _, id := range ids {
			idsStr = append(idsStr, id.String())
		}

	}
	prt.logger.LogAttrs(
		ctx,
		slog.LevelInfo,
		"Cleaned up password reset tokens",
		slog.Int("count", len(idsStr)),
		slog.String("ids", strings.Join(idsStr, ", ")),
	)
	return nil
}
