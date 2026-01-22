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

type mockOrderStore struct {
	createOrderFn      func(ctx context.Context, params db.CreateOrderParams) (db.Order, error)
	getOrderFn         func(ctx context.Context, id uuid.UUID) (db.Order, error)
	listOrdersFn       func(ctx context.Context) ([]db.Order, error)
	listOrdersByUserFn func(ctx context.Context, userID uuid.UUID) ([]db.Order, error)
	updateOrderFn      func(ctx context.Context, params db.UpdateOrderParams) (db.Order, error)
	deleteOrderFn      func(ctx context.Context, id uuid.UUID) error
}

func (m *mockOrderStore) CreateOrder(ctx context.Context, params db.CreateOrderParams) (db.Order, error) {
	return m.createOrderFn(ctx, params)
}
func (m *mockOrderStore) GetOrder(ctx context.Context, id uuid.UUID) (db.Order, error) {
	return m.getOrderFn(ctx, id)
}
func (m *mockOrderStore) ListOrders(ctx context.Context) ([]db.Order, error) {
	return m.listOrdersFn(ctx)
}
func (m *mockOrderStore) ListOrdersByUser(ctx context.Context, userID uuid.UUID) ([]db.Order, error) {
	return m.listOrdersByUserFn(ctx, userID)
}
func (m *mockOrderStore) UpdateOrder(ctx context.Context, params db.UpdateOrderParams) (db.Order, error) {
	return m.updateOrderFn(ctx, params)
}
func (m *mockOrderStore) DeleteOrder(ctx context.Context, id uuid.UUID) error {
	return m.deleteOrderFn(ctx, id)
}

func TestOrderHandler_CreateOrder(t *testing.T) {
	mockStore := &mockOrderStore{
		createOrderFn: func(ctx context.Context, params db.CreateOrderParams) (db.Order, error) {
			return db.Order{UserID: params.UserID, Total: params.Total}, nil
		},
	}
	h := NewOrderHandler(mockStore)

	body, _ := json.Marshal(CreateOrderRequest{UserID: uuid.New(), Total: "100.00", Status: "pending"})
	req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %v", w.Code)
	}
}

func TestOrderHandler_GetOrder(t *testing.T) {
	id := uuid.New()
	mockStore := &mockOrderStore{
		getOrderFn: func(ctx context.Context, uid uuid.UUID) (db.Order, error) {
			return db.Order{ID: uid, Total: "50.00"}, nil
		},
	}
	h := NewOrderHandler(mockStore)

	req := httptest.NewRequest("GET", "/orders?id="+id.String(), nil)
	w := httptest.NewRecorder()

	h.GetOrder(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestOrderHandler_ListOrders(t *testing.T) {
	mockStore := &mockOrderStore{
		listOrdersFn: func(ctx context.Context) ([]db.Order, error) {
			return []db.Order{{Total: "10.00"}}, nil
		},
	}
	h := NewOrderHandler(mockStore)

	req := httptest.NewRequest("GET", "/orders/all", nil)
	w := httptest.NewRecorder()

	h.ListOrders(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestOrderHandler_ListOrdersByUser(t *testing.T) {
	userID := uuid.New()
	mockStore := &mockOrderStore{
		listOrdersByUserFn: func(ctx context.Context, uid uuid.UUID) ([]db.Order, error) {
			return []db.Order{{UserID: uid, Total: "10.00"}}, nil
		},
	}
	h := NewOrderHandler(mockStore)

	req := httptest.NewRequest("GET", "/orders/all?user_id="+userID.String(), nil)
	w := httptest.NewRecorder()

	h.ListOrders(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestOrderHandler_UpdateOrder(t *testing.T) {
	mockStore := &mockOrderStore{
		updateOrderFn: func(ctx context.Context, params db.UpdateOrderParams) (db.Order, error) {
			return db.Order{ID: params.ID, Total: params.Total}, nil
		},
	}
	h := NewOrderHandler(mockStore)

	body, _ := json.Marshal(UpdateOrderRequest{ID: uuid.New(), Total: "99.99", Status: "shipped"})
	req := httptest.NewRequest("PUT", "/orders", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	h.UpdateOrder(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", w.Code)
	}
}

func TestOrderHandler_DeleteOrder(t *testing.T) {
	mockStore := &mockOrderStore{
		deleteOrderFn: func(ctx context.Context, id uuid.UUID) error {
			return nil
		},
	}
	h := NewOrderHandler(mockStore)

	req := httptest.NewRequest("DELETE", "/orders?id="+uuid.New().String(), nil)
	w := httptest.NewRecorder()

	h.DeleteOrder(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %v", w.Code)
	}
}

func TestOrderHandler_CreateOrder_Validation(t *testing.T) {
	h := NewOrderHandler(&mockOrderStore{})

	tests := []struct {
		name string
		req  CreateOrderRequest
	}{
		{"empty user_id", CreateOrderRequest{Total: "10.00", Status: "pending"}},
		{"empty total", CreateOrderRequest{UserID: uuid.New(), Status: "pending"}},
		{"empty status", CreateOrderRequest{UserID: uuid.New(), Total: "10.00"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.req)
			req := httptest.NewRequest("POST", "/orders", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			h.CreateOrder(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status 400, got %v", w.Code)
			}
		})
	}
}
