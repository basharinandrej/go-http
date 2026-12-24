package handler

import (
	"encoding/json"
	"go-http/internal/model"
	"go-http/internal/repository"
	"go-http/internal/service"
	"net/http"
	"strconv"
)

type Health struct {
	Status string `json:"status"`
}

type ItemHandler struct {
	svc *service.ItemService
}

func NewItemHandler(svc *service.ItemService) *ItemHandler {
	return &ItemHandler{svc: svc}
}

func (h *ItemHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.CheckHealth)

	mux.HandleFunc("GET /items", h.List)
	mux.HandleFunc("GET /item/{id}", h.Get)
	mux.HandleFunc("POST /item", h.Create)
}

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	result := h.svc.GetAll()

	json.NewEncoder(w).Encode(result)
}

func (h *ItemHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Невалидный параметр", http.StatusBadRequest)
		return
	}

	result, err := repository.NewInMemoryItemRepo().HandleGetItemById(id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var item model.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "невалидный JSON", http.StatusBadRequest)
		return
	}

	result, _ := repository.NewInMemoryItemRepo().HandleCreateItem(item)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(result)
}

func (h *ItemHandler) CheckHealth(w http.ResponseWriter, r *http.Request) {
	result := Health{
		Status: "Ok1",
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
