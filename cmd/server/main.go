package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"

	"go-http/internal/model"
)

type Health struct {
	Status string `json:"status"`
}

var itemFirst = model.Item{
	ID:          "1",
	Title:       "Заголовок тестового item",
	Description: "Описание для тестового item",
	Price:       10000,
}
var itemSecond = model.Item{
	ID:          "2",
	Title:       "Заголовок второго тестового item",
	Description: "Описание для второго тестового item",
	Price:       15000,
}
var mapItems = map[int]model.Item{
	1: itemFirst,
	2: itemSecond,
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handleHealth)

	mux.HandleFunc("GET /items", handleGetItems)
	mux.HandleFunc("GET /item/{id}", handleGetItemById)
	mux.HandleFunc("POST /item", handleCreateItem)

	fmt.Println("Server starting....")
	http.ListenAndServe(":3000", mux)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	result := Health{
		Status: "Ok",
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func handleGetItems(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	mapToSlice := slices.Collect(maps.Values(mapItems))
	json.NewEncoder(w).Encode(mapToSlice)

}

func handleGetItemById(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Невалидный параметр", http.StatusBadRequest)
		return
	}

	item, ok := mapItems[id]
	if !ok {
		http.Error(w, model.ErrNotFound.Error(), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

func handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var item model.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "невалидный JSON", http.StatusBadRequest)
		return
	}

	length := len(mapItems)
	length++
	nextId := length

	item.ID = strconv.Itoa(length)
	mapItems[nextId] = item

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}
