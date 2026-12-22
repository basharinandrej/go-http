package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go-http/internal/model"
)

type Health struct {
	Status string `json:"status"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", handleHealth)

	mux.HandleFunc("GET /items", handleGetItems)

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
	item := model.Item{
		ID:          "1",
		Title:       "Заголовок тестового item",
		Description: "Описание для тестового item",
		Price:       10000,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(item)
}
