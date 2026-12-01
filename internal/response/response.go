package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"library-management-api/internal/services"
)

type Response struct {
	StatusCode   int     `json:"statusCode"`
	IsSuccess    bool    `json:"isSuccess"`
	Result       any     `json:"result"`
	ErrorCode    *string `json:"errorCode"`
	ErrorMessage *string `json:"errorMessage"`
}

func Write(w http.ResponseWriter, status int, data Response) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func Success(w http.ResponseWriter, status int, result any) {
	Write(w, status, Response{
		StatusCode: status,
		IsSuccess:  true,
		Result:     result,
	})
}

func Error(w http.ResponseWriter, status int, code, message string) {
	Write(w, status, Response{
		StatusCode:   status,
		IsSuccess:    false,
		Result:       nil,
		ErrorCode:    &code,
		ErrorMessage: &message,
	})
}

func HandleError(w http.ResponseWriter, err error) {
	var apiError *services.APIError

	if errors.As(err, &apiError) {
		Error(w, apiError.Status, apiError.Code, apiError.Message)
		return
	}

	Error(w, 500, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
}
