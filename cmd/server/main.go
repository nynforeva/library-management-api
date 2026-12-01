package main

import (
	"log"
	"net/http"
	"time"

	"library-management-api/internal/router"
	"library-management-api/internal/services"
	"library-management-api/internal/storage"
)

func main() {
	store := storage.NewMemory()
	service := services.NewService(store)
	handler := router.NewRouter(service)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Library Management API started")
	log.Println("Server: http://localhost:8080")

	log.Fatal(server.ListenAndServe())
}
