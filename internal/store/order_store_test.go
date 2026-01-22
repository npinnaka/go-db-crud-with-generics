package store

import (
	"context"
	"go-db-crud-with-generics/internal/db"
	"testing"

	"github.com/google/uuid"
)

type mockOrderQuerier struct {
	db.Querier
	createOrderFn      func(ctx context.Context, arg db.CreateOrderParams) (db.Order, error)
	getOrderFn         func(ctx context.Context, id uuid.UUID) (db.Order, error)
	listOrdersFn       func(ctx context.Context) ([]db.Order, error)
	listOrdersByUserFn func(ctx context.Context, userID uuid.UUID) ([]db.Order, error)
	updateOrderFn      func(ctx context.Context, arg db.UpdateOrderParams) (db.Order, error)
	deleteOrderFn      func(ctx context.Context, id uuid.UUID) error
}

func (m *mockOrderQuerier) CreateOrder(ctx context.Context, arg db.CreateOrderParams) (db.Order, error) {
	return m.createOrderFn(ctx, arg)
}
func (m *mockOrderQuerier) GetOrder(ctx context.Context, id uuid.UUID) (db.Order, error) {
	return m.getOrderFn(ctx, id)
}
func (m *mockOrderQuerier) ListOrders(ctx context.Context) ([]db.Order, error) {
	return m.listOrdersFn(ctx)
}
func (m *mockOrderQuerier) ListOrdersByUser(ctx context.Context, userID uuid.UUID) ([]db.Order, error) {
	return m.listOrdersByUserFn(ctx, userID)
}
func (m *mockOrderQuerier) UpdateOrder(ctx context.Context, arg db.UpdateOrderParams) (db.Order, error) {
	return m.updateOrderFn(ctx, arg)
}
func (m *mockOrderQuerier) DeleteOrder(ctx context.Context, id uuid.UUID) error {
	return m.deleteOrderFn(ctx, id)
}

func TestOrderStore_CreateOrder(t *testing.T) {
	mockQ := &mockOrderQuerier{
		createOrderFn: func(ctx context.Context, arg db.CreateOrderParams) (db.Order, error) {
			return db.Order{UserID: arg.UserID, Total: arg.Total}, nil
		},
	}
	s := NewOrderStore(mockQ)
	userID := uuid.New()
	order, err := s.CreateOrder(context.Background(), db.CreateOrderParams{UserID: userID, Total: "100.00"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if order.UserID != userID {
		t.Errorf("expected %v, got %v", userID, order.UserID)
	}
}

func TestOrderStore_GetOrder(t *testing.T) {
	id := uuid.New()
	mockQ := &mockOrderQuerier{
		getOrderFn: func(ctx context.Context, uid uuid.UUID) (db.Order, error) {
			return db.Order{ID: uid, Total: "50.00"}, nil
		},
	}
	s := NewOrderStore(mockQ)
	order, err := s.GetOrder(context.Background(), id)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if order.ID != id {
		t.Errorf("expected %v, got %v", id, order.ID)
	}
}

func TestOrderStore_ListOrders(t *testing.T) {
	mockQ := &mockOrderQuerier{
		listOrdersFn: func(ctx context.Context) ([]db.Order, error) {
			return []db.Order{{Total: "10.00"}, {Total: "20.00"}}, nil
		},
	}
	s := NewOrderStore(mockQ)
	orders, err := s.ListOrders(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(orders) != 2 {
		t.Errorf("expected 2 orders, got %v", len(orders))
	}
}

func TestOrderStore_ListOrdersByUser(t *testing.T) {
	userID := uuid.New()
	mockQ := &mockOrderQuerier{
		listOrdersByUserFn: func(ctx context.Context, uid uuid.UUID) ([]db.Order, error) {
			return []db.Order{{UserID: uid, Total: "15.00"}}, nil
		},
	}
	s := NewOrderStore(mockQ)
	orders, err := s.ListOrdersByUser(context.Background(), userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(orders) != 1 || orders[0].UserID != userID {
		t.Errorf("unexpected orders list")
	}
}

func TestOrderStore_UpdateOrder(t *testing.T) {
	mockQ := &mockOrderQuerier{
		updateOrderFn: func(ctx context.Context, arg db.UpdateOrderParams) (db.Order, error) {
			return db.Order{ID: arg.ID, Total: arg.Total}, nil
		},
	}
	s := NewOrderStore(mockQ)
	id := uuid.New()
	order, err := s.UpdateOrder(context.Background(), db.UpdateOrderParams{ID: id, Total: "99.99"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if order.Total != "99.99" {
		t.Errorf("expected 99.99, got %v", order.Total)
	}
}

func TestOrderStore_DeleteOrder(t *testing.T) {
	mockQ := &mockOrderQuerier{
		deleteOrderFn: func(ctx context.Context, id uuid.UUID) error {
			return nil
		},
	}
	s := NewOrderStore(mockQ)
	err := s.DeleteOrder(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
