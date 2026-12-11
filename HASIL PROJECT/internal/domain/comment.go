package domain

import (
	"context"
	"time"
)

// TaskComment merepresentasikan tabel `komentar_tugas`.
type TaskComment struct {
	ID         int64     `json:"id"`
	TaskID     int64     `json:"id_tugas"`
	UserID     int64     `json:"id_pengguna"`
	AuthorName string    `json:"nama_penulis,omitempty"`
	Content    string    `json:"isi"`
	CreatedAt  time.Time `json:"dibuat_pada"`
	UpdatedAt  time.Time `json:"diperbarui_pada"`
}

// CommentInput adalah payload JSON untuk menambah/mengubah komentar.
type CommentInput struct {
	Content string `json:"isi"`
}

// CommentRepository mendefinisikan kontrak akses data untuk tabel `komentar_tugas`.
type CommentRepository interface {
	Create(ctx context.Context, c *TaskComment) (int64, error)
	FindByTaskID(ctx context.Context, taskID int64) ([]TaskComment, error)
	FindByID(ctx context.Context, id int64) (*TaskComment, error)
	Update(ctx context.Context, c *TaskComment) error
	Delete(ctx context.Context, id int64) error
}
