package store

import (
	"context"
	"go-db-crud-with-generics/internal/db"
	"go-db-crud-with-generics/internal/repository"

	"github.com/google/uuid"
)

type OrderStore interface {
	CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error)
	GetOrder(ctx context.Context, id uuid.UUID) (db.Order, error)
	ListOrders(ctx context.Context) ([]db.Order, error)
	ListOrdersByUser(ctx context.Context, userID uuid.UUID) ([]db.Order, error)
	UpdateOrder(ctx context.Context, params db.UpdateOrderParams) (db.Order, error)
	DeleteOrder(ctx context.Context, id uuid.UUID) error
}

type orderStore struct {
	queries db.Querier
}

func NewOrderStore(queries db.Querier) OrderStore {
	return &orderStore{queries: queries}
}

func (s *orderStore) CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error) {
	return repository.Insert(ctx, s.queries, s.queries.CreateOrder, params)
}

func (s *orderStore) GetOrder(ctx context.Context, id uuid.UUID) (db.Order, error) {
	return repository.SelectOne(ctx, s.queries, s.queries.GetOrder, id)
}

func (s *orderStore) ListOrders(ctx context.Context) ([]db.Order, error) {
	return repository.SelectAll(ctx, s.queries, s.queries.ListOrders)
}

func (s *orderStore) ListOrdersByUser(ctx context.Context, userID uuid.UUID) ([]db.Order, error) {
	return repository.SelectAllWithArg(ctx, s.queries, s.queries.ListOrdersByUser, userID)
}

func (s *orderStore) UpdateOrder(ctx context.Context, params db.UpdateOrderParams) (db.Order, error) {
	return repository.Update(ctx, s.queries, s.queries.UpdateOrder, params)
}

func (s *orderStore) DeleteOrder(ctx context.Context, id uuid.UUID) error {
	return repository.Delete(ctx, s.queries, s.queries.DeleteOrder, id)
}
