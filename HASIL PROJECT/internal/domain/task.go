package domain

import (
	"context"
	"time"
)

const (
	TaskPriorityLow    = "rendah"
	TaskPriorityMedium = "sedang"
	TaskPriorityHigh   = "tinggi"

	TaskStatusTodo       = "belum_dikerjakan"
	TaskStatusInProgress = "sedang_dikerjakan"
	TaskStatusDone       = "selesai"
)

// Task merepresentasikan tabel `tugas`.
type Task struct {
	ID           int64      `json:"id"`
	ProjectID    int64      `json:"id_proyek"`
	AssigneeID   *int64     `json:"id_penanggung_jawab"`
	AssigneeName string     `json:"nama_penanggung_jawab,omitempty"`
	Title        string     `json:"judul"`
	Description  string     `json:"deskripsi"`
	Priority     string     `json:"prioritas"`
	Status       string     `json:"status"`
	DueDate      *time.Time `json:"tenggat_waktu,omitempty"`
	CreatedAt    time.Time  `json:"dibuat_pada"`
	UpdatedAt    time.Time  `json:"diperbarui_pada"`
}

// TaskFilter menyimpan parameter query untuk memfilter tugas.
type TaskFilter struct {
	ProjectID int64
	Status    string
	Priority  string
	Limit     int
	Offset    int
}

// TaskInput adalah payload JSON untuk membuat atau mengubah tugas.
// TenggatWaktu memakai format string "YYYY-MM-DD" agar mudah dikirim dari Postman/Hoppscotch.
type TaskInput struct {
	AssigneeID  *int64  `json:"id_penanggung_jawab"`
	Title       string  `json:"judul"`
	Description string  `json:"deskripsi"`
	Priority    string  `json:"prioritas"`
	Status      string  `json:"status"`
	DueDate     *string `json:"tenggat_waktu"`
}

// TaskRepository mendefinisikan kontrak akses data untuk tabel `tugas`.
type TaskRepository interface {
	Create(ctx context.Context, t *Task) (int64, error)
	FindAll(ctx context.Context, filter TaskFilter) ([]Task, error)
	FindByID(ctx context.Context, id int64) (*Task, error)
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id int64) error
}
