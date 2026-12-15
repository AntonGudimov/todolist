package auth

import (
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"math"
	"time"

	"github.com/google/uuid"
)

func (s *AuthPostgresRepositorySuite) TestAddPasswordResetTokenOk() {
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

	tokenHash := "test token hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	token, err := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(err)

	s.Assert().Equal(createPasswordResetTokenParams.ID, token.ID)
	s.Assert().Equal(createPasswordResetTokenParams.UserID, token.UserID)
	s.Assert().Equal(createPasswordResetTokenParams.TokenHash, token.TokenHash)
	s.Assert().WithinDuration(
		time.Now().UTC(),
		token.CreatedAt,
		time.Second,
	)
	s.Assert().WithinDuration(
		createPasswordResetTokenParams.ExpiresAt,
		token.ExpiresAt,
		time.Millisecond,
	)
}

func (s *AuthPostgresRepositorySuite) TestRevokePasswordResetTokensByUserIDOk() {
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

	tokenHash := "test token hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	token, err := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(err)

	s.Assert().Equal(createPasswordResetTokenParams.ID, token.ID)
	s.Assert().Equal(createPasswordResetTokenParams.UserID, token.UserID)
	s.Assert().Equal(createPasswordResetTokenParams.TokenHash, token.TokenHash)
	s.Assert().WithinDuration(
		time.Now().UTC(),
		token.CreatedAt,
		time.Second,
	)
	s.Assert().WithinDuration(
		createPasswordResetTokenParams.ExpiresAt,
		token.ExpiresAt,
		time.Millisecond,
	)
}

func (s *AuthPostgresRepositorySuite) TestGetPasswordResetTokensByTokenHash() {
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

	tokenHash := "test token hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	token, tokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(tokenErr)

	passwordResetToken, err := s.repo.GetPasswordResetTokensByTokenHash(s.ctx, token.TokenHash)
	s.Require().NoError(err)

	s.Assert().Equal(token.ID, passwordResetToken.ID)
	s.Assert().Equal(token.UserID, passwordResetToken.UserID)
	s.Assert().Equal(token.TokenHash, passwordResetToken.TokenHash)
	s.Assert().WithinDuration(
		token.ExpiresAt,
		passwordResetToken.ExpiresAt,
		time.Millisecond,
	)
	s.Assert().WithinDuration(
		token.CreatedAt,
		passwordResetToken.CreatedAt,
		time.Millisecond,
	)
	s.Assert().Equal(token.UsedAt, passwordResetToken.UsedAt)
}

func (s *AuthPostgresRepositorySuite) TestGetPasswordResetTokensByTokenHashNotFoundErr() {
	_, err := s.repo.GetPasswordResetTokensByTokenHash(s.ctx, "test token hash")
	s.Assert().ErrorIs(err, domain.ErrPasswordResetTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestUsePasswordResetTokenOk() {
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

	tokenHash := "test token hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    createUserParams.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	token, tokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(tokenErr)

	err := s.repo.UsePasswordResetToken(s.ctx, token.ID)
	s.Require().NoError(err)

	token, tokenErr = s.repo.GetPasswordResetTokensByTokenHash(s.ctx, token.TokenHash)
	s.Require().NoError(tokenErr)

	actualUsedAt := *token.UsedAt
	s.Assert().WithinDuration(time.Now().UTC(), actualUsedAt.UTC(), time.Second)
}

func (s *AuthPostgresRepositorySuite) TestCleanupPasswordResetTokensByCutoffOk() {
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
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(-retention),
	}
	_, passwordResetTokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(passwordResetTokenErr)

	ids, err := s.repo.CleanupPasswordResetTokens(s.ctx, createPasswordResetTokenParams.ExpiresAt, 1)
	s.Require().NoError(err)

	passwordResetToken, getPasswordResetTokenErr := s.repo.GetPasswordResetTokensByTokenHash(s.ctx, tokenHash)

	s.Assert().Contains(ids, createPasswordResetTokenParams.ID)
	s.Assert().Equal(domain.PasswordResetToken{}, passwordResetToken)
	s.Assert().ErrorIs(getPasswordResetTokenErr, domain.ErrPasswordResetTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestCleanupPasswordResetTokensByUsedAtOk() {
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

	tokenHash := "test hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	_, passwordResetTokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(passwordResetTokenErr)

	usePasswordResetTokenErr := s.repo.UsePasswordResetToken(s.ctx, createPasswordResetTokenParams.ID)
	s.Require().NoError(usePasswordResetTokenErr)

	ids, err := s.repo.CleanupPasswordResetTokens(s.ctx, createPasswordResetTokenParams.ExpiresAt, 1)
	s.Require().NoError(err)

	passwordResetToken, getPasswordResetTokenErr := s.repo.GetPasswordResetTokensByTokenHash(s.ctx, tokenHash)

	s.Assert().Contains(ids, createPasswordResetTokenParams.ID)
	s.Assert().Equal(domain.PasswordResetToken{}, passwordResetToken)
	s.Assert().ErrorIs(getPasswordResetTokenErr, domain.ErrPasswordResetTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestCleanupPasswordResetTokensByRevokedAtOk() {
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

	tokenHash := "test hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	_, passwordResetTokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(passwordResetTokenErr)

	newTokenHash := "new token hash"
	createNewPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: newTokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	_, newPasswordResetTokenErr := s.repo.CreatePasswordResetToken(s.ctx, createNewPasswordResetTokenParams)
	s.Require().NoError(newPasswordResetTokenErr)

	usePasswordResetTokenErr := s.repo.UsePasswordResetToken(s.ctx, createPasswordResetTokenParams.ID)
	s.Require().NoError(usePasswordResetTokenErr)

	ids, err := s.repo.CleanupPasswordResetTokens(s.ctx, createPasswordResetTokenParams.ExpiresAt, 1)
	s.Require().NoError(err)

	passwordResetToken, getPasswordResetTokenErr := s.repo.GetPasswordResetTokensByTokenHash(s.ctx, tokenHash)

	s.Assert().Contains(ids, createPasswordResetTokenParams.ID)
	s.Assert().Equal(domain.PasswordResetToken{}, passwordResetToken)
	s.Assert().ErrorIs(getPasswordResetTokenErr, domain.ErrPasswordResetTokenNotFound)
}

func (s *AuthPostgresRepositorySuite) TestCleanupPasswordResetTokensNoDeleteOk() {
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

	tokenHash := "test hash"
	createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(time.Hour),
	}
	_, passwordResetTokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
	s.Require().NoError(passwordResetTokenErr)

	ids, err := s.repo.CleanupPasswordResetTokens(
		s.ctx, createPasswordResetTokenParams.ExpiresAt.Add(-time.Hour), 1,
	)
	s.Require().NoError(err)

	passwordResetToken, getPasswordResetTokenErr := s.repo.GetPasswordResetTokensByTokenHash(s.ctx, tokenHash)

	s.Assert().Empty(ids)
	s.Assert().Equal(createPasswordResetTokenParams.ID, passwordResetToken.ID)
	s.Assert().Equal(tokenHash, passwordResetToken.TokenHash)
	s.Assert().NoError(getPasswordResetTokenErr)
}

func (s *AuthPostgresRepositorySuite) TestCleanupPasswordResetTokensByBatchOk() {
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
	paswordResetTokensLen := 5
	for range paswordResetTokensLen {
		tokenHash := uuid.New().String()
		createPasswordResetTokenParams := domain.CreatePasswordResetTokenParams{
			ID:        uuid.New(),
			UserID:    userID,
			TokenHash: tokenHash,
			ExpiresAt: expiresAt,
		}
		_, passwordResetTokenErr := s.repo.CreatePasswordResetToken(s.ctx, createPasswordResetTokenParams)
		s.Require().NoError(passwordResetTokenErr)
	}
	batchSize := 2
	expectedDeletedPasswordResetTokensCountArr := []int{batchSize, batchSize, batchSize - 1}

	actualDeletedPasswordResetTokensCountArr := make([]int, 0, paswordResetTokensLen)
	for range int(math.Ceil(float64(paswordResetTokensLen) / float64(batchSize))) {
		ids, err := s.repo.CleanupPasswordResetTokens(s.ctx, expiresAt, batchSize)
		s.Require().NoError(err)
		actualDeletedPasswordResetTokensCountArr = append(actualDeletedPasswordResetTokensCountArr, len(ids))
	}
	s.Assert().Equal(expectedDeletedPasswordResetTokensCountArr, actualDeletedPasswordResetTokensCountArr)
}
