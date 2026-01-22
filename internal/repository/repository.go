package repository

import (
	"context"
	"go-db-crud-with-generics/internal/db"
)

func Insert[T any, R any](ctx context.Context, q db.Querier, fn func(context.Context, T) (R, error), arg T) (R, error) {
	return fn(ctx, arg)
}

func SelectOne[T any, R any](ctx context.Context, q db.Querier, fn func(context.Context, T) (R, error), arg T) (R, error) {
	return fn(ctx, arg)
}

func Update[T any, R any](ctx context.Context, q db.Querier, fn func(context.Context, T) (R, error), arg T) (R, error) {
	return fn(ctx, arg)
}

func Delete[T any](ctx context.Context, q db.Querier, fn func(context.Context, T) error, arg T) error {
	return fn(ctx, arg)
}

func SelectAll[R any](ctx context.Context, q db.Querier, fn func(context.Context) ([]R, error)) ([]R, error) {
	return fn(ctx)
}

func SelectAllWithArg[T any, R any](ctx context.Context, q db.Querier, fn func(context.Context, T) ([]R, error), arg T) ([]R, error) {
	return fn(ctx, arg)
}
