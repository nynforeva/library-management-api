package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"library-management-api/internal/services"
	"library-management-api/internal/storage"
)

func TestBooksHTTP(t *testing.T) {
	handler := NewRouter(
		services.NewService(storage.NewMemory()),
	)

	body := `{
		"title": "Над пропастью во ржи",
		"author": "Джером Сэлинджер",
		"year": 1951,
		"genre": "Роман",
		"totalCopies": 3
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/books",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != 201 {
		t.Fatalf("Expected 201, got %d", recorder.Code)
	}

	request = httptest.NewRequest(
		http.MethodGet,
		"/api/books/1",
		nil,
	)

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != 200 {
		t.Fatalf("Expected 200, got %d", recorder.Code)
	}

	var result struct {
		IsSuccess bool `json:"isSuccess"`
		Result    struct {
			ID    int    `json:"id"`
			Title string `json:"title"`
		} `json:"result"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}

	if !result.IsSuccess || result.Result.ID != 1 ||
		result.Result.Title != "Над пропастью во ржи" {
		t.Fatal("Incorrect JSON response")
	}
}

func TestHTTPErrorResponses(t *testing.T) {
	handler := NewRouter(
		services.NewService(storage.NewMemory()),
	)

	tests := []struct {
		method string
		path   string
		body   string
		status int
	}{
		{"GET", "/api/books/999", "", 404},
		{"GET", "/api/unknown", "", 404},
		{"PATCH", "/api/books", "", 405},
		{"GET", "/api/books/abc", "", 400},
		{"POST", "/api/books", "{", 400},
		{"POST", "/api/books", "{}", 400},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(
				test.method,
				test.path,
				strings.NewReader(test.body),
			)

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)

			if recorder.Code != test.status {
				t.Fatalf(
					"Expected %d, got %d",
					test.status,
					recorder.Code,
				)
			}

			var result struct {
				StatusCode int     `json:"statusCode"`
				IsSuccess  bool    `json:"isSuccess"`
				ErrorCode  *string `json:"errorCode"`
			}

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&result,
			); err != nil {
				t.Fatal(err)
			}

			if result.IsSuccess || result.ErrorCode == nil ||
				result.StatusCode != test.status {
				t.Fatal("Incorrect error response")
			}
		})
	}
}
