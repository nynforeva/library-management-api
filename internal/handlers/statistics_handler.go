package handlers

import (
	"net/http"

	"library-management-api/internal/response"
)

func (h *Handler) Statistics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		MethodNotAllowed(w, "GET")
		return
	}

	response.Success(w, 200, h.Service.GetStatistics())
}
