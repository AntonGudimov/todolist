package auth

import (
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"math"
	"time"

	"github.com/google/uuid"
)

func (s *AuthPostgresRepositorySuite) TestCreateRefreshToken() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	_, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		FamilyID:  uuid.New(),
		TokenHash: "test token hash",
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 1),
	}
	refreshToken, err := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(err)

	s.Assert().Equal(createRefreshTokenParams.ID, refreshToken.ID)
	s.Assert().Equal(createRefreshTokenParams.UserID, refreshToken.UserID)
	s.Assert().Equal(createRefreshTokenParams.TokenHash, refreshToken.TokenHash)
	s.Assert().Equal(createRefreshTokenParams.FamilyID, refreshToken.FamilyID)
	s.Assert().Equal(createRefreshTokenParams.ExpiresAt, createRefreshTokenParams.ExpiresAt)
	s.Assert().WithinDuration(
		time.Now().UTC(),
		refreshToken.CreatedAt,
		time.Second,
	)
	s.Assert().Nil(refreshToken.RevokedAt)
}

func (s *AuthPostgresRepositorySuite) TestGetRefreshTokenByHashOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	_, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		FamilyID:  uuid.New(),
		TokenHash: "test token hash",
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 1),
	}
	_, err := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(err)

	refreshToken, refreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, createRefreshTokenParams.TokenHash)
	s.Require().NoError(refreshTokenErr)

	s.Assert().Equal(createRefreshTokenParams.ID, refreshToken.ID)
}

func (s *AuthPostgresRepositorySuite) TestGetRefreshTokenByHashNotFound() {
	_, refreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, "test hash")
	s.Assert().ErrorIs(refreshTokenErr, domain.ErrRefreshTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestRevokeRefreshTokenByHashOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	_, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		FamilyID:  uuid.New(),
		TokenHash: "test token hash",
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 1),
	}
	_, createTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(createTokenErr)

	err := s.repo.RevokeRefreshTokenByHash(s.ctx, createRefreshTokenParams.TokenHash)
	s.Require().NoError(err)

	refreshToken, refreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, createRefreshTokenParams.TokenHash)
	s.Require().NoError(refreshTokenErr)

	s.Assert().Equal(createRefreshTokenParams.ID, refreshToken.ID)
	s.Assert().NotNil(refreshToken.RevokedAt)
	s.Assert().WithinDuration(
		time.Now().UTC(),
		*refreshToken.RevokedAt,
		time.Second,
	)
}

func (s *AuthPostgresRepositorySuite) TestRevokeRefreshTokensByFamilyIDOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	_, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		FamilyID:  uuid.New(),
		TokenHash: "test token hash",
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 1),
	}
	_, createTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(createTokenErr)

	revokeErr := s.repo.RevokeRefreshTokensByFamilyID(s.ctx, createRefreshTokenParams.FamilyID)
	s.Require().NoError(revokeErr)

	refreshToken, refreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, createRefreshTokenParams.TokenHash)
	s.Require().NoError(refreshTokenErr)

	s.Assert().Equal(createRefreshTokenParams.ID, refreshToken.ID)
	s.Assert().NotNil(refreshToken.RevokedAt)
	s.Assert().WithinDuration(
		time.Now().UTC(),
		*refreshToken.RevokedAt,
		time.Second,
	)
}

func (s *AuthPostgresRepositorySuite) TestRevokeRefreshTokensByUserIDOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	_, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		FamilyID:  uuid.New(),
		TokenHash: "test token hash",
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 1),
	}
	_, createTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(createTokenErr)

	revokeErr := s.repo.RevokeRefreshTokenByUserID(s.ctx, createRefreshTokenParams.UserID)
	s.Require().NoError(revokeErr)

	refreshToken, refreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, createRefreshTokenParams.TokenHash)
	s.Require().NoError(refreshTokenErr)

	s.Assert().Equal(createRefreshTokenParams.ID, refreshToken.ID)
	s.Assert().NotNil(refreshToken.RevokedAt)
	s.Assert().WithinDuration(
		time.Now().UTC(),
		*refreshToken.RevokedAt,
		time.Second,
	)
}

func (s *AuthPostgresRepositorySuite) TestCleanupRefreshTokensByCutoffOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	userID, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	retention := 2 * time.Hour
	tokenHash := "test hash"
	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		FamilyID:  uuid.New(),
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(-retention),
	}
	_, refreshTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(refreshTokenErr)

	ids, err := s.repo.CleanupRefreshTokens(s.ctx, createRefreshTokenParams.ExpiresAt, 1)
	s.Require().NoError(err)

	refreshToken, getRefreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, tokenHash)

	s.Assert().Contains(ids, createRefreshTokenParams.ID)
	s.Assert().Equal(domain.RefreshToken{}, refreshToken)
	s.Assert().ErrorIs(getRefreshTokenErr, domain.ErrRefreshTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestCleanupRefreshTokensByRevokedAtOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	userID, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	retention := 2 * time.Hour
	tokenHash := "test hash"
	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		FamilyID:  uuid.New(),
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(-retention),
	}
	_, refreshTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(refreshTokenErr)

	revokeRefreshTokenErr := s.repo.RevokeRefreshTokenByHash(s.ctx, createRefreshTokenParams.TokenHash)
	s.Require().NoError(revokeRefreshTokenErr)

	ids, err := s.repo.CleanupRefreshTokens(s.ctx, createRefreshTokenParams.ExpiresAt, 1)
	s.Require().NoError(err)

	refreshToken, getRefreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, tokenHash)

	s.Assert().Contains(ids, createRefreshTokenParams.ID)
	s.Assert().Equal(domain.RefreshToken{}, refreshToken)
	s.Assert().ErrorIs(getRefreshTokenErr, domain.ErrRefreshTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestCleanupRefreshTokensNoDeleteOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	userID, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	retention := 2 * time.Hour
	tokenHash := "test hash"
	createRefreshTokenParams := domain.CreateRefreshTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		FamilyID:  uuid.New(),
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(-retention),
	}
	_, refreshTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
	s.Require().NoError(refreshTokenErr)

	ids, err := s.repo.CleanupRefreshTokens(
		s.ctx, createRefreshTokenParams.ExpiresAt.Add(-time.Hour), 1,
	)
	s.Require().NoError(err)

	refreshToken, getRefreshTokenErr := s.repo.GetRefreshTokenByHash(s.ctx, tokenHash)

	s.Assert().Empty(ids)
	s.Assert().Equal(createRefreshTokenParams.ID, refreshToken.ID)
	s.Assert().Equal(tokenHash, refreshToken.TokenHash)
	s.Assert().NoError(getRefreshTokenErr)
}

func (s *AuthPostgresRepositorySuite) TestCleanupRefreshTokensByBatchOk() {
	createUserParams := domain.CreateUserParams{
		ID:           uuid.New(),
		Name:         "Test name",
		Email:        "Test email",
		PasswordHash: "Test password",
	}
	userID, registerErr := s.repo.Register(
		s.ctx, createUserParams,
	)
	s.Require().NoError(registerErr)

	retention := 2 * time.Hour
	expiresAt := time.Now().UTC().Add(-retention)
	refreshTokensLen := 5
	for range refreshTokensLen {
		tokenHash := uuid.New().String()
		createRefreshTokenParams := domain.CreateRefreshTokenParams{
			ID:        uuid.New(),
			UserID:    userID,
			FamilyID:  uuid.New(),
			TokenHash: tokenHash,
			ExpiresAt: expiresAt,
		}
		_, refreshTokenErr := s.repo.CreateRefreshToken(s.ctx, createRefreshTokenParams)
		s.Require().NoError(refreshTokenErr)
	}
	batchSize := 2
	expectedDeletedRefreshTokensCountArr := []int{batchSize, batchSize, batchSize - 1}

	actualDeletedRefreshTokensCountArr := make([]int, 0, refreshTokensLen)
	for range int(math.Ceil(float64(refreshTokensLen) / float64(batchSize))) {
		ids, err := s.repo.CleanupRefreshTokens(s.ctx, expiresAt, batchSize)
		s.Require().NoError(err)
		actualDeletedRefreshTokensCountArr = append(actualDeletedRefreshTokensCountArr, len(ids))
	}
	s.Assert().Equal(expectedDeletedRefreshTokensCountArr, actualDeletedRefreshTokensCountArr)
}
