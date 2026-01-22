package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"go-db-crud-with-generics/internal/db"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type mockUserStore struct {
	createUserFn func(ctx context.Context, params db.CreateUserParams) (db.User, error)
	getUserFn    func(ctx context.Context, id uuid.UUID) (db.User, error)
	listUsersFn  func(ctx context.Context) ([]db.User, error)
	updateUserFn func(ctx context.Context, params db.UpdateUserParams) (db.User, error)
	deleteUserFn func(ctx context.Context, id uuid.UUID) error
}

func (m *mockUserStore) CreateUser(ctx context.Context, params db.CreateUserParams) (db.User, error) {
	return m.createUserFn(ctx, params)
}
func (m *mockUserStore) GetUser(ctx context.Context, id uuid.UUID) (db.User, error) {
	return m.getUserFn(ctx, id)
}
func (m *mockUserStore) ListUsers(ctx context.Context) ([]db.User, error) {
	return m.listUsersFn(ctx)
}
func (m *mockUserStore) UpdateUser(ctx context.Context, params db.UpdateUserParams) (db.User, error) {
	return m.updateUserFn(ctx, params)
}
func (m *mockUserStore) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return m.deleteUserFn(ctx, id)
}

func TestUserHandler_CreateUser(t *testing.T) {
	mockStore := &mockUserStore{
		createUserFn: func(ctx context.Context, params db.CreateUserParams) (db.User, error) {
			return db.User{Name: params.Name, Email: params.Email}, nil
		},
	}
	h := NewUserHandler(mockStore)

	body, _ := json.Marshal(CreateUserRequest{Name: "Alice", Email: "alice@example.com"})
	req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.CreateUser(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %v", w.Code)
	}
}

func TestUserHandler_GetUser(t *testing.T) {
	id := uuid.New()
	mockStore := &mockUserStore{
		getUserFn: func(ctx context.Context, uid uuid.UUID) (db.User, error) {
			return db.User{ID: uid, Name: "Alice"}, nil
		},
	}
	h := NewUserHandler(mockStore)

	req := httptest.NewRequest("GET", "/users?id="+id.String(), nil)
	w := httptest.NewRecorder()

	h.GetUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestUserHandler_ListUsers(t *testing.T) {
	mockStore := &mockUserStore{
		listUsersFn: func(ctx context.Context) ([]db.User, error) {
			return []db.User{{Name: "Alice"}}, nil
		},
	}
	h := NewUserHandler(mockStore)

	req := httptest.NewRequest("GET", "/users/all", nil)
	w := httptest.NewRecorder()

	h.ListUsers(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestUserHandler_UpdateUser(t *testing.T) {
	mockStore := &mockUserStore{
		updateUserFn: func(ctx context.Context, params db.UpdateUserParams) (db.User, error) {
			return db.User{ID: params.ID, Name: params.Name}, nil
		},
	}
	h := NewUserHandler(mockStore)

	body, _ := json.Marshal(UpdateUserRequest{ID: uuid.New(), Name: "Alice Updated", Email: "alice@example.com"})
	req := httptest.NewRequest("PUT", "/users", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.UpdateUser(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestUserHandler_DeleteUser(t *testing.T) {
	mockStore := &mockUserStore{
		deleteUserFn: func(ctx context.Context, id uuid.UUID) error {
			return nil
		},
	}
	h := NewUserHandler(mockStore)

	req := httptest.NewRequest("DELETE", "/users?id="+uuid.New().String(), nil)
	w := httptest.NewRecorder()

	h.DeleteUser(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %v", w.Code)
	}
}

func TestUserHandler_CreateUser_Validation(t *testing.T) {
	h := NewUserHandler(&mockUserStore{})

	tests := []struct {
		name string
		req  CreateUserRequest
	}{
		{"empty name", CreateUserRequest{Email: "test@example.com"}},
		{"empty email", CreateUserRequest{Name: "Test"}},
		{"invalid email", CreateUserRequest{Name: "Test", Email: "invalid"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.req)
			req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			h.CreateUser(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %v", w.Code)
			}
		})
	}
}
