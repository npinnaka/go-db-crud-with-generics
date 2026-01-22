package store

import (
	"context"
	"go-db-crud-with-generics/internal/db"
	"go-db-crud-with-generics/internal/repository"

	"github.com/google/uuid"
)

type UserStore interface {
	CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (db.User, error)
	ListUsers(ctx context.Context) ([]db.User, error)
	UpdateUser(ctx context.Context, params db.UpdateUserParams) (db.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type store struct {
	queries db.Querier
}

func NewUserStore(queries db.Querier) UserStore {
	return &store{queries: queries}
}

func (s *store) CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error) {
	return repository.Insert(ctx, s.queries, s.queries.CreateUser, params)
}

func (s *store) GetUser(ctx context.Context, id uuid.UUID) (db.User, error) {
	return repository.SelectOne(ctx, s.queries, s.queries.GetUser, id)
}

func (s *store) ListUsers(ctx context.Context) ([]db.User, error) {
	return repository.SelectAll(ctx, s.queries, s.queries.ListUsers)
}

func (s *store) UpdateUser(ctx context.Context, params db.UpdateUserParams) (db.User, error) {
	return repository.Update(ctx, s.queries, s.queries.UpdateUser, params)
}

func (s *store) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return repository.Delete(ctx, s.queries, s.queries.DeleteUser, id)
}
