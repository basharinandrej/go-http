package main

import (
	"fmt"
	"net/http"

	"go-http/internal/handler"
	"go-http/internal/repository"
	"go-http/internal/service"
)

func main() {
	repo := repository.NewInMemoryItemRepo()
	svc := service.NewItemService(repo)
	h := handler.NewItemHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	fmt.Println("Server starting....")
	http.ListenAndServe(":3000", mux)
}
