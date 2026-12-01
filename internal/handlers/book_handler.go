package handlers

import (
	"net/http"
	"strconv"

	"library-management-api/internal/models"
	"library-management-api/internal/response"
)

func (h *Handler) Books(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		response.Success(w, 200, h.Service.GetBooks())

	case http.MethodPost:
		var book models.Book

		if !ReadJSON(w, r, &book) {
			return
		}

		result, err := h.Service.CreateBook(book)
		SendResult(w, 201, result, err)

	default:
		MethodNotAllowed(w, "GET, POST")
	}
}

func (h *Handler) BookByID(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodPut, http.MethodDelete:
	default:
		MethodNotAllowed(w, "GET, PUT, DELETE")
		return
	}

	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	switch r.Method {
	case http.MethodGet:
		result, err := h.Service.GetBook(id)
		SendResult(w, 200, result, err)

	case http.MethodPut:
		var book models.Book

		if !ReadJSON(w, r, &book) {
			return
		}

		result, err := h.Service.UpdateBook(id, book)
		SendResult(w, 200, result, err)

	case http.MethodDelete:
		err := h.Service.DeleteBook(id)
		SendResult(w, 200, "Книга успешно удалена", err)
	}
}

func (h *Handler) SearchBooks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	query := r.URL.Query()

	title := query.Get("title")
	author := query.Get("author")
	genre := query.Get("genre")

	year := 0

	if query.Has("year") {
		value, err := strconv.Atoi(query.Get("year"))

		if err != nil || value <= 0 {
			response.Error(w, 400, "INVALID_YEAR", "Некорректный год")
			return
		}

		year = value
	}

	result := h.Service.SearchBooks(title, author, genre, year)

	response.Success(w, 200, result)
}
