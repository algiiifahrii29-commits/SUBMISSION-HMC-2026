package domain

import (
	"context"
	"time"
)

// Category merepresentasikan tabel `kategori`.
type Category struct {
	ID          int64     `json:"id"`
	Name        string    `json:"nama"`
	Description string    `json:"deskripsi"`
	CreatedAt   time.Time `json:"dibuat_pada"`
	UpdatedAt   time.Time `json:"diperbarui_pada"`
}

// CategoryInput digunakan untuk Create dan Update kategori.
type CategoryInput struct {
	Name        string `json:"nama"`
	Description string `json:"deskripsi"`
}

// CategoryRepository mendefinisikan kontrak akses data untuk tabel `kategori`.
type CategoryRepository interface {
	Create(ctx context.Context, cat *Category) (int64, error)
	FindAll(ctx context.Context) ([]Category, error)
	FindByID(ctx context.Context, id int64) (*Category, error)
	Update(ctx context.Context, cat *Category) error
	Delete(ctx context.Context, id int64) error
}
