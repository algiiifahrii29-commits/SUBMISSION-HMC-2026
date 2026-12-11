package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"taskflow-api/internal/domain"
)

type taskRepository struct {
	db *sql.DB
}

// NewTaskRepository membuat implementasi MySQL untuk domain.TaskRepository.
func NewTaskRepository(db *sql.DB) domain.TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, t *domain.Task) (int64, error) {
	const query = `
		INSERT INTO tugas (id_proyek, id_penanggung_jawab, judul, deskripsi, prioritas, status, tenggat_waktu)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query,
		t.ProjectID,
		t.AssigneeID,
		t.Title,
		t.Description,
		t.Priority,
		t.Status,
		t.DueDate,
	)
	if err != nil {
		if isForeignKeyViolation(err) {
			return 0, domain.NewValidationError("id_proyek atau id_penanggung_jawab tidak valid")
		}
		return 0, fmt.Errorf("gagal membuat tugas: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mengambil id tugas: %w", err)
	}
	return id, nil
}

func (r *taskRepository) FindAll(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, error) {
	baseQuery := `
		SELECT
			t.id, t.id_proyek, t.id_penanggung_jawab, COALESCE(u.nama, ''),
			t.judul, t.deskripsi, t.prioritas, t.status, t.tenggat_waktu,
			t.dibuat_pada, t.diperbarui_pada
		FROM tugas t
		LEFT JOIN pengguna u ON u.id = t.id_penanggung_jawab
	`

	var conditions []string
	var args []any

	if filter.ProjectID > 0 {
		conditions = append(conditions, "t.id_proyek = ?")
		args = append(args, filter.ProjectID)
	}
	if filter.Status != "" {
		conditions = append(conditions, "t.status = ?")
		args = append(args, filter.Status)
	}
	if filter.Priority != "" {
		conditions = append(conditions, "t.prioritas = ?")
		args = append(args, filter.Priority)
	}

	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}

	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	baseQuery += " ORDER BY t.dibuat_pada DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar tugas: %w", err)
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi tugas: %w", err)
	}
	return tasks, nil
}

func (r *taskRepository) FindByID(ctx context.Context, id int64) (*domain.Task, error) {
	const query = `
		SELECT
			t.id, t.id_proyek, t.id_penanggung_jawab, COALESCE(u.nama, ''),
			t.judul, t.deskripsi, t.prioritas, t.status, t.tenggat_waktu,
			t.dibuat_pada, t.diperbarui_pada
		FROM tugas t
		LEFT JOIN pengguna u ON u.id = t.id_penanggung_jawab
		WHERE t.id = ?
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: tugas dengan id %d", domain.ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail tugas: %w", err)
	}
	return t, nil
}

func (r *taskRepository) Update(ctx context.Context, t *domain.Task) error {
	const query = `
		UPDATE tugas
		SET id_penanggung_jawab = ?, judul = ?, deskripsi = ?, prioritas = ?, status = ?, tenggat_waktu = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query,
		t.AssigneeID,
		t.Title,
		t.Description,
		t.Priority,
		t.Status,
		t.DueDate,
		t.ID,
	)
	if err != nil {
		if isForeignKeyViolation(err) {
			return domain.NewValidationError("id_penanggung_jawab tidak ditemukan")
		}
		return fmt.Errorf("gagal update tugas: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected update tugas: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: tugas dengan id %d", domain.ErrNotFound, t.ID)
	}
	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tugas WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus tugas: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected delete tugas: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: tugas dengan id %d", domain.ErrNotFound, id)
	}
	return nil
}

func scanTask(scanner rowScanner) (*domain.Task, error) {
	var t domain.Task
	var assigneeID sql.NullInt64
	var dueDate sql.NullTime

	err := scanner.Scan(
		&t.ID,
		&t.ProjectID,
		&assigneeID,
		&t.AssigneeName,
		&t.Title,
		&t.Description,
		&t.Priority,
		&t.Status,
		&dueDate,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if assigneeID.Valid {
		val := assigneeID.Int64
		t.AssigneeID = &val
	}
	if dueDate.Valid {
		val := dueDate.Time
		t.DueDate = &val
	}
	return &t, nil
}
