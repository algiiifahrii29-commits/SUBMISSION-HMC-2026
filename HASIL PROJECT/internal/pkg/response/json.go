package response

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"taskflow-api/internal/domain"
)

// Envelope membungkus semua response API dengan format JSON yang konsisten.
type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// JSON menulis payload struct ke response HTTP dengan header Content-Type application/json.
func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("gagal encode response JSON: %v", err)
	}
}

// Success mengirim response sukses terstandar.
func Success(w http.ResponseWriter, status int, message string, data any) {
	JSON(w, status, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error mengirim response error terstandar.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, Envelope{
		Success: false,
		Error:   message,
	})
}

// HandleError memetakan domain error menjadi HTTP status code yang tepat.
// Ini menjaga agar Service Layer tidak perlu tahu tentang HTTP status code.
func HandleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUnauthorized):
		Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrNotFound):
		Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrConflict):
		Error(w, http.StatusConflict, err.Error())
	default:
		log.Printf("internal server error: %v", err)
		Error(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
	}
}
