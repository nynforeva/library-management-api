package handlers

import (
	"net/http"

	"library-management-api/internal/response"
)

type BorrowRequest struct {
	BookID   int `json:"bookId"`
	ReaderID int `json:"readerId"`
}

func (h *Handler) Loans(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		response.Success(w, 200, h.Service.GetLoans())

	case http.MethodPost:
		var request BorrowRequest

		if !ReadJSON(w, r, &request) {
			return
		}

		if request.BookID <= 0 || request.ReaderID <= 0 {
			response.Error(w, 400, "INVALID_LOAN", "Укажите корректные ID книги и читателя")
			return
		}

		result, err := h.Service.BorrowBook(
			request.BookID,
			request.ReaderID,
		)

		SendResult(w, 201, result, err)

	default:
		MethodNotAllowed(w, "GET, POST")
	}
}

func (h *Handler) LoanByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.GetLoan(id)
	SendResult(w, 200, result, err)
}

func (h *Handler) ReturnLoan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		MethodNotAllowed(w, "PUT")
		return
	}

	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.ReturnBook(id)
	SendResult(w, 200, result, err)
}

func (h *Handler) ActiveLoans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	response.Success(w, 200, h.Service.GetActiveLoans())
}
