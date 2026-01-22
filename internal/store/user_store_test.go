package store

import (
	"context"
	"go-db-crud-with-generics/internal/db"
	"testing"

	"github.com/google/uuid"
)

type mockUserQuerier struct {
	db.Querier
	createUserFn func(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	getUserFn    func(ctx context.Context, id uuid.UUID) (db.User, error)
	listUsersFn  func(ctx context.Context) ([]db.User, error)
	updateUserFn func(ctx context.Context, arg db.UpdateUserParams) (db.User, error)
	deleteUserFn func(ctx context.Context, id uuid.UUID) error
}

func (m *mockUserQuerier) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	return m.createUserFn(ctx, arg)
}
func (m *mockUserQuerier) GetUser(ctx context.Context, id uuid.UUID) (db.User, error) {
	return m.getUserFn(ctx, id)
}
func (m *mockUserQuerier) ListUsers(ctx context.Context) ([]db.User, error) {
	return m.listUsersFn(ctx)
}
func (m *mockUserQuerier) UpdateUser(ctx context.Context, arg db.UpdateUserParams) (db.User, error) {
	return m.updateUserFn(ctx, arg)
}
func (m *mockUserQuerier) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return m.deleteUserFn(ctx, id)
}

func TestUserStore_CreateUser(t *testing.T) {
	mockQ := &mockUserQuerier{
		createUserFn: func(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
			return db.User{Name: arg.Name, Email: arg.Email}, nil
		},
	}
	s := NewUserStore(mockQ)
	user, err := s.CreateUser(context.Background(), db.CreateUserParams{Name: "Alice", Email: "alice@example.com"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice, got %v", user.Name)
	}
}

func TestUserStore_GetUser(t *testing.T) {
	id := uuid.New()
	mockQ := &mockUserQuerier{
		getUserFn: func(ctx context.Context, uid uuid.UUID) (db.User, error) {
			return db.User{ID: uid, Name: "Alice"}, nil
		},
	}
	s := NewUserStore(mockQ)
	user, err := s.GetUser(context.Background(), id)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.ID != id {
		t.Errorf("expected %v, got %v", id, user.ID)
	}
}

func TestUserStore_ListUsers(t *testing.T) {
	mockQ := &mockUserQuerier{
		listUsersFn: func(ctx context.Context) ([]db.User, error) {
			return []db.User{{Name: "Alice"}, {Name: "Bob"}}, nil
		},
	}
	s := NewUserStore(mockQ)
	users, err := s.ListUsers(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users, got %v", len(users))
	}
}

func TestUserStore_UpdateUser(t *testing.T) {
	mockQ := &mockUserQuerier{
		updateUserFn: func(ctx context.Context, arg db.UpdateUserParams) (db.User, error) {
			return db.User{ID: arg.ID, Name: arg.Name}, nil
		},
	}
	s := NewUserStore(mockQ)
	id := uuid.New()
	user, err := s.UpdateUser(context.Background(), db.UpdateUserParams{ID: id, Name: "Alice Updated"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Name != "Alice Updated" {
		t.Errorf("expected Alice Updated, got %v", user.Name)
	}
}

func TestUserStore_DeleteUser(t *testing.T) {
	mockQ := &mockUserQuerier{
		deleteUserFn: func(ctx context.Context, id uuid.UUID) error {
			return nil
		},
	}
	s := NewUserStore(mockQ)
	err := s.DeleteUser(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
