package repository

import (
	"context"
	"errors"
	"go-db-crud-with-generics/internal/db"
	"testing"
)

type mockQuerier struct {
	db.Querier
}

func TestInsert(t *testing.T) {
	ctx := context.Background()
	arg := "test input"
	expectedRes := "test response"

	fn := func(ctx context.Context, a string) (string, error) {
		if a != arg {
			return "", errors.New("wrong argument")
		}
		return expectedRes, nil
	}

	res, err := Insert(ctx, &mockQuerier{}, fn, arg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res != expectedRes {
		t.Errorf("expected %v, got %v", expectedRes, res)
	}
}

func TestSelectOne(t *testing.T) {
	ctx := context.Background()
	arg := 123
	expectedRes := "found"

	fn := func(ctx context.Context, a int) (string, error) {
		if a != arg {
			return "", errors.New("not found")
		}
		return expectedRes, nil
	}

	res, err := SelectOne(ctx, &mockQuerier{}, fn, arg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res != expectedRes {
		t.Errorf("expected %v, got %v", expectedRes, res)
	}
}

func TestUpdate(t *testing.T) {
	ctx := context.Background()
	arg := "update this"
	expectedRes := "updated"

	fn := func(ctx context.Context, a string) (string, error) {
		return expectedRes, nil
	}

	res, err := Update(ctx, &mockQuerier{}, fn, arg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res != expectedRes {
		t.Errorf("expected %v, got %v", expectedRes, res)
	}
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	arg := 456

	fn := func(ctx context.Context, a int) error {
		if a != arg {
			return errors.New("wrong id")
		}
		return nil
	}

	err := Delete(ctx, &mockQuerier{}, fn, arg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestSelectAll(t *testing.T) {
	ctx := context.Background()
	expectedRes := []string{"one", "two"}

	fn := func(ctx context.Context) ([]string, error) {
		return expectedRes, nil
	}

	res, err := SelectAll(ctx, &mockQuerier{}, fn)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(res) != len(expectedRes) {
		t.Errorf("expected length %v, got %v", len(expectedRes), len(res))
	}
}

func TestSelectAllWithArg(t *testing.T) {
	ctx := context.Background()
	arg := "filter"
	expectedRes := []string{"one", "two"}

	fn := func(ctx context.Context, a string) ([]string, error) {
		if a != arg {
			return nil, errors.New("wrong argument")
		}
		return expectedRes, nil
	}

	res, err := SelectAllWithArg(ctx, &mockQuerier{}, fn, arg)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(res) != len(expectedRes) {
		t.Errorf("expected length %v, got %v", len(expectedRes), len(res))
	}
}
