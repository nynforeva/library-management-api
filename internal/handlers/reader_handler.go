package handlers

import (
	"net/http"

	"library-management-api/internal/models"
	"library-management-api/internal/response"
)

func (h *Handler) Readers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		response.Success(w, 200, h.Service.GetReaders())

	case http.MethodPost:
		var reader models.Reader

		if !ReadJSON(w, r, &reader) {
			return
		}

		result, err := h.Service.CreateReader(reader)
		SendResult(w, 201, result, err)

	default:
		MethodNotAllowed(w, "GET, POST")
	}
}

func (h *Handler) ReaderByID(w http.ResponseWriter, r *http.Request) {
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
		result, err := h.Service.GetReader(id)
		SendResult(w, 200, result, err)

	case http.MethodPut:
		var reader models.Reader

		if !ReadJSON(w, r, &reader) {
			return
		}

		result, err := h.Service.UpdateReader(id, reader)
		SendResult(w, 200, result, err)

	case http.MethodDelete:
		err := h.Service.DeleteReader(id)
		SendResult(w, 200, "Читатель успешно удалён", err)
	}
}

func (h *Handler) ReaderLoans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	id, ok := ParseID(w, r)

	if !ok {
		return
	}

	result, err := h.Service.GetReaderLoans(id)
	SendResult(w, 200, result, err)
}

func (h *Handler) SearchReaders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	name := r.URL.Query().Get("name")

	response.Success(w, 200, h.Service.SearchReaders(name))
}
