package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors untuk memisahkan error bisnis dari detail HTTP.
// Handler cukup mengecek error ini menggunakan errors.Is() untuk menentukan status HTTP.
var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrConflict     = errors.New("data sudah ada atau bentrok")
	ErrUnauthorized = errors.New("autentikasi gagal atau token tidak valid")
	ErrForbidden    = errors.New("anda tidak memiliki izin untuk aksi ini")
	ErrValidation   = errors.New("input tidak valid")
)

// ValidationError membungkus ErrValidation dengan pesan spesifik agar mudah dibaca klien.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// NewValidationError membuat ValidationError terformat.
func NewValidationError(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}
