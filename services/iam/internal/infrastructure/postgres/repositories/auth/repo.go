package auth

import (
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"github.com/AntonGudimov/todolist/services/iam/internal/infrastructure/postgres/generated"
)

type AuthPostgresRepository struct {
	q *generated.Queries
}

func NewAuthPostgresRepository(q *generated.Queries) domain.AuthRepository {
	return &AuthPostgresRepository{q: q}
}
