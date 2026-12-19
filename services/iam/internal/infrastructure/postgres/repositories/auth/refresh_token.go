package auth

import (
	"context"
	"errors"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"github.com/AntonGudimov/todolist/services/iam/internal/infrastructure/postgres/generated"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (a *AuthPostgresRepository) CreateRefreshToken(ctx context.Context, params domain.CreateRefreshTokenParams) (domain.RefreshToken, error) {
	refreshToken, err := a.q.AddRefreshToken(
		ctx,
		generated.AddRefreshTokenParams{
			ID:        pgtype.UUID{Bytes: params.ID, Valid: true},
			UserID:    pgtype.UUID{Bytes: params.UserID, Valid: true},
			FamilyID:  pgtype.UUID{Bytes: params.FamilyID, Valid: true},
			TokenHash: params.TokenHash,
			ExpiresAt: pgtype.Timestamptz{Time: params.ExpiresAt, Valid: true},
		},
	)
	if err != nil {
		return domain.RefreshToken{}, err
	}
	return domain.RefreshToken{
		ID:        refreshToken.ID.Bytes,
		UserID:    refreshToken.UserID.Bytes,
		FamilyID:  refreshToken.FamilyID.Bytes,
		TokenHash: refreshToken.TokenHash,
		ExpiresAt: refreshToken.ExpiresAt.Time.UTC(),
		CreatedAt: refreshToken.CreatedAt.Time.UTC(),
		RevokedAt: nil,
	}, nil
}

func (a *AuthPostgresRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	refreshToken, err := a.q.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.RefreshToken{}, domain.ErrRefreshTokenNotFound
		}
		return domain.RefreshToken{}, err
	}
	var revokedAt *time.Time
	if refreshToken.RevokedAt.Valid {
		revokedAt = &refreshToken.RevokedAt.Time
	}
	return domain.RefreshToken{
		ID:        refreshToken.ID.Bytes,
		UserID:    refreshToken.UserID.Bytes,
		FamilyID:  refreshToken.FamilyID.Bytes,
		TokenHash: refreshToken.TokenHash,
		ExpiresAt: refreshToken.ExpiresAt.Time,
		CreatedAt: refreshToken.CreatedAt.Time,
		RevokedAt: revokedAt,
	}, nil
}

func (a *AuthPostgresRepository) RevokeRefreshTokenByHash(ctx context.Context, tokenHash string) error {
	err := a.q.RevokeRefreshTokenByHash(ctx, tokenHash)
	return err
}

func (a *AuthPostgresRepository) RevokeRefreshTokensByFamilyID(ctx context.Context, familyID uuid.UUID) error {
	err := a.q.RevokeRefreshTokensByFamilyId(ctx, pgtype.UUID{Bytes: familyID, Valid: true})
	return err
}

func (a *AuthPostgresRepository) RevokeRefreshTokenByUserID(ctx context.Context, userID uuid.UUID) error {
	err := a.q.RevokeRefreshTokensByUserId(ctx, pgtype.UUID{Bytes: userID, Valid: true})
	return err
}

func (a *AuthPostgresRepository) CleanupRefreshTokens(ctx context.Context, cutoff time.Time, batchSize int) ([]uuid.UUID, error) {
	result, err := a.q.CleanupRefreshTokens(
		ctx,
		generated.CleanupRefreshTokensParams{
			ExpiresAt: pgtype.Timestamptz{Time: cutoff.UTC(), Valid: true},
			Limit:     int32(batchSize),
		},
	)
	ids := make([]uuid.UUID, 0, cap(result))
	for _, id := range result {
		ids = append(ids, uuid.UUID(id.Bytes))
	}
	return ids, err
}
