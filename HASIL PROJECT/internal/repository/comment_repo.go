package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"taskflow-api/internal/domain"
)

type commentRepository struct {
	db *sql.DB
}

// NewCommentRepository membuat implementasi MySQL untuk domain.CommentRepository.
func NewCommentRepository(db *sql.DB) domain.CommentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, c *domain.TaskComment) (int64, error) {
	const query = `
		INSERT INTO komentar_tugas (id_tugas, id_pengguna, isi)
		VALUES (?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, c.TaskID, c.UserID, c.Content)
	if err != nil {
		if isForeignKeyViolation(err) {
			return 0, domain.NewValidationError("id_tugas atau id_pengguna tidak ditemukan")
		}
		return 0, fmt.Errorf("gagal menambah komentar: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mengambil id komentar: %w", err)
	}
	return id, nil
}

func (r *commentRepository) FindByTaskID(ctx context.Context, taskID int64) ([]domain.TaskComment, error) {
	const query = `
		SELECT k.id, k.id_tugas, k.id_pengguna, u.nama, k.isi, k.dibuat_pada, k.diperbarui_pada
		FROM komentar_tugas k
		INNER JOIN pengguna u ON u.id = k.id_pengguna
		WHERE k.id_tugas = ?
		ORDER BY k.dibuat_pada ASC
	`
	rows, err := r.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil komentar tugas: %w", err)
	}
	defer rows.Close()

	comments := make([]domain.TaskComment, 0)
	for rows.Next() {
		var c domain.TaskComment
		if err := rows.Scan(&c.ID, &c.TaskID, &c.UserID, &c.AuthorName, &c.Content, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("gagal membaca komentar: %w", err)
		}
		comments = append(comments, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi komentar: %w", err)
	}
	return comments, nil
}

func (r *commentRepository) FindByID(ctx context.Context, id int64) (*domain.TaskComment, error) {
	const query = `
		SELECT k.id, k.id_tugas, k.id_pengguna, u.nama, k.isi, k.dibuat_pada, k.diperbarui_pada
		FROM komentar_tugas k
		INNER JOIN pengguna u ON u.id = k.id_pengguna
		WHERE k.id = ?
		LIMIT 1
	`
	var c domain.TaskComment
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.TaskID,
		&c.UserID,
		&c.AuthorName,
		&c.Content,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: komentar dengan id %d", domain.ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail komentar: %w", err)
	}
	return &c, nil
}

func (r *commentRepository) Update(ctx context.Context, c *domain.TaskComment) error {
	const query = `
		UPDATE komentar_tugas
		SET isi = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, c.Content, c.ID)
	if err != nil {
		return fmt.Errorf("gagal update komentar: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected update komentar: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: komentar dengan id %d", domain.ErrNotFound, c.ID)
	}
	return nil
}

func (r *commentRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM komentar_tugas WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus komentar: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected delete komentar: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: komentar dengan id %d", domain.ErrNotFound, id)
	}
	return nil
}
