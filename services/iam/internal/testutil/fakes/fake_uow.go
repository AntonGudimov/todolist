package fakes

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
)

type FakeUnitOfWork struct {
	Db       *FakeDB
	AuthRepo *FakeAuthRepository
}

func NewFakeUnitOfWork(db *FakeDB) *FakeUnitOfWork {
	return &FakeUnitOfWork{Db: db, AuthRepo: NewFakeAuthRepository(db)}
}

func (u *FakeUnitOfWork) Auth() domain.AuthRepository {
	return u.AuthRepo
}

func (u *FakeUnitOfWork) Do(ctx context.Context, fn func(domain.UnitOfWork) error) error {
	return fn(u)
}
