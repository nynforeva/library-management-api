package router

import (
	"net/http"
	"path"

	"library-management-api/internal/handlers"
	"library-management-api/internal/middleware"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

func NewRouter(service *services.Service) http.Handler {
	mux := http.NewServeMux()
	h := handlers.NewHandler(service)

	mux.HandleFunc("/api/books", h.Books)
	mux.HandleFunc("/api/books/{id}", h.BookByID)
	mux.HandleFunc("/api/books/search", h.SearchBooks)

	mux.HandleFunc("/api/readers", h.Readers)
	mux.HandleFunc("/api/readers/{id}", h.ReaderByID)
	mux.HandleFunc("/api/readers/{id}/loans", h.ReaderLoans)
	mux.HandleFunc("/api/readers/search", h.SearchReaders)

	mux.HandleFunc("/api/loans", h.Loans)
	mux.HandleFunc("/api/loans/{id}", h.LoanByID)
	mux.HandleFunc("/api/loans/{id}/return", h.ReturnLoan)
	mux.HandleFunc("/api/loans/active", h.ActiveLoans)

	mux.HandleFunc("/api/statistics", h.Statistics)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, 404, "ROUTE_NOT_FOUND", "Маршрут не найден")
	})

	return middleware.Logging(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != path.Clean(r.URL.Path) {
				response.Error(w, 404, "ROUTE_NOT_FOUND", "Маршрут не найден")
				return
			}

			mux.ServeHTTP(w, r)
		},
	))
}
