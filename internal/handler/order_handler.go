package handler

import (
	"encoding/json"
	"go-db-crud-with-generics/internal/db"
	"go-db-crud-with-generics/internal/store"
	"log"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type OrderHandler struct {
	store    store.OrderStore
	validate *validator.Validate
}

func NewOrderHandler(store store.OrderStore) *OrderHandler {
	return &OrderHandler{
		store:    store,
		validate: validator.New(),
	}
}

type CreateOrderRequest struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
	Total  string    `json:"total" validate:"required"`
	Status string    `json:"status" validate:"required"`
}

type UpdateOrderRequest struct {
	ID     uuid.UUID `json:"id" validate:"required"`
	Total  string    `json:"total" validate:"required"`
	Status string    `json:"status" validate:"required"`
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	params := db.CreateOrderParams{
		UserID: req.UserID,
		Total:  req.Total,
		Status: req.Status,
	}

	order, err := h.store.CreateOrder(r.Context(), params)
	if err != nil {
		log.Printf("Error creating order: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	order, err := h.store.GetOrder(r.Context(), id)
	if err != nil {
		log.Printf("Error getting order: %v", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.URL.Query().Get("user_id")
	if userIDStr != "" {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			http.Error(w, "invalid user_id", http.StatusBadRequest)
			return
		}
		orders, err := h.store.ListOrdersByUser(r.Context(), userID)
		if err != nil {
			log.Printf("Error listing orders by user: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(orders)
		return
	}

	orders, err := h.store.ListOrders(r.Context())
	if err != nil {
		log.Printf("Error listing orders: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {
	var req UpdateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	params := db.UpdateOrderParams{
		ID:     req.ID,
		Total:  req.Total,
		Status: req.Status,
	}

	order, err := h.store.UpdateOrder(r.Context(), params)
	if err != nil {
		log.Printf("Error updating order: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	err = h.store.DeleteOrder(r.Context(), id)
	if err != nil {
		log.Printf("Error deleting order: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
