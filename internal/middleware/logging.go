package middleware

import (
	"log"
	"net/http"
	"time"

	"library-management-api/internal/response"
)

type StatusWriter struct {
	http.ResponseWriter
	Status  int
	Written bool
}

func (w *StatusWriter) WriteHeader(status int) {
	if w.Written {
		return
	}

	w.Status = status
	w.Written = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *StatusWriter) Write(data []byte) (int, error) {
	if !w.Written {
		w.WriteHeader(http.StatusOK)
	}

	return w.ResponseWriter.Write(data)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		writer := &StatusWriter{
			ResponseWriter: w,
			Status:         http.StatusOK,
		}

		defer func() {
			if err := recover(); err != nil {
				log.Printf("Server error: %v", err)

				if !writer.Written {
					response.Error(writer, 500, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
				}
			}

			log.Printf(
				"%s %s | Status: %d | Duration: %s",
				r.Method,
				r.URL.RequestURI(),
				writer.Status,
				time.Since(start),
			)
		}()

		next.ServeHTTP(writer, r)
	})
}
