package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Health struct {
	Status string `json:"status"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		result := Health{
			Status: "Ok",
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(result)
	})

	fmt.Println("Server starting....")
	http.ListenAndServe(":3000", mux)
}
