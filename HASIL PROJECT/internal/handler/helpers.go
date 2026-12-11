package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"taskflow-api/internal/domain"
	"taskflow-api/internal/middleware"
)

// decodeJSON membaca body JSON dan menolak field yang tidak dikenal atau format rusak.
func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return domain.NewValidationError("request body tidak boleh kosong")
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return domain.NewValidationError("format JSON tidak valid: %v", err)
	}
	return nil
}

// parseIDParam membaca URL param Chi (misal /projects/{id}) dan mengonversinya menjadi int64 positif.
func parseIDParam(r *http.Request, param string) (int64, error) {
	raw := chi.URLParam(r, param)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.NewValidationError("parameter %s harus berupa angka positif", param)
	}
	return id, nil
}

// parseQueryInt membaca query param integer dengan nilai default jika kosong.
func parseQueryInt(r *http.Request, key string, fallback int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return val
}

// currentUser mengambil user dari context atau mengembalikan error terstandar.
func currentUser(r *http.Request) (middleware.AuthUser, error) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		return middleware.AuthUser{}, errors.New("auth user missing from context")
	}
	return user, nil
}
