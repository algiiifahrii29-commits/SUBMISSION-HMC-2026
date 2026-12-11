package domain

import (
	"context"
	"time"
)

const (
	ProjectStatusActive    = "aktif"
	ProjectStatusCompleted = "selesai"
	ProjectStatusArchived  = "arsip"
)

// Project merepresentasikan tabel `proyek`.
type Project struct {
	ID           int64     `json:"id"`
	OwnerID      int64     `json:"id_pemilik"`
	OwnerName    string    `json:"nama_pemilik,omitempty"`
	CategoryID   *int64    `json:"id_kategori"`
	CategoryName string    `json:"nama_kategori,omitempty"`
	Title        string    `json:"judul"`
	Description  string    `json:"deskripsi"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"dibuat_pada"`
	UpdatedAt    time.Time `json:"diperbarui_pada"`
}

// ProjectFilter menyimpan parameter query untuk filter dan paginasi daftar proyek.
type ProjectFilter struct {
	OwnerID int64
	Status  string
	Search  string
	Limit   int
	Offset  int
}

// ProjectInput adalah payload JSON untuk membuat atau mengubah proyek.
type ProjectInput struct {
	CategoryID  *int64 `json:"id_kategori"`
	Title       string `json:"judul"`
	Description string `json:"deskripsi"`
	Status      string `json:"status"`
}

// ProjectRepository mendefinisikan kontrak akses data untuk tabel `proyek`.
type ProjectRepository interface {
	Create(ctx context.Context, p *Project) (int64, error)
	FindAll(ctx context.Context, filter ProjectFilter) ([]Project, error)
	FindByID(ctx context.Context, id int64) (*Project, error)
	Update(ctx context.Context, p *Project) error
	Delete(ctx context.Context, id int64) error
}
