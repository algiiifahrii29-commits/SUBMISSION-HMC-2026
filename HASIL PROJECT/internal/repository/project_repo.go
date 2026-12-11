package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"taskflow-api/internal/domain"
)

type projectRepository struct {
	db *sql.DB
}

// NewProjectRepository membuat implementasi MySQL untuk domain.ProjectRepository.
func NewProjectRepository(db *sql.DB) domain.ProjectRepository {
	return &projectRepository{db: db}
}

func (r *projectRepository) Create(ctx context.Context, p *domain.Project) (int64, error) {
	const query = `
		INSERT INTO proyek (id_pemilik, id_kategori, judul, deskripsi, status)
		VALUES (?, ?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, p.OwnerID, p.CategoryID, p.Title, p.Description, p.Status)
	if err != nil {
		if isForeignKeyViolation(err) {
			return 0, domain.NewValidationError("id_kategori atau id_pemilik tidak ditemukan")
		}
		return 0, fmt.Errorf("gagal membuat proyek: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mengambil id proyek: %w", err)
	}
	return id, nil
}

func (r *projectRepository) FindAll(ctx context.Context, filter domain.ProjectFilter) ([]domain.Project, error) {
	baseQuery := `
		SELECT
			p.id, p.id_pemilik, u.nama, p.id_kategori, COALESCE(k.nama, ''),
			p.judul, p.deskripsi, p.status, p.dibuat_pada, p.diperbarui_pada
		FROM proyek p
		INNER JOIN pengguna u ON u.id = p.id_pemilik
		LEFT JOIN kategori k ON k.id = p.id_kategori
	`

	var conditions []string
	var args []any

	if filter.OwnerID > 0 {
		conditions = append(conditions, "p.id_pemilik = ?")
		args = append(args, filter.OwnerID)
	}
	if filter.Status != "" {
		conditions = append(conditions, "p.status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conditions = append(conditions, "(p.judul LIKE ? OR p.deskripsi LIKE ?)")
		pattern := "%" + filter.Search + "%"
		args = append(args, pattern, pattern)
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

	baseQuery += " ORDER BY p.dibuat_pada DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar proyek: %w", err)
	}
	defer rows.Close()

	projects := make([]domain.Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi proyek: %w", err)
	}
	return projects, nil
}

func (r *projectRepository) FindByID(ctx context.Context, id int64) (*domain.Project, error) {
	const query = `
		SELECT
			p.id, p.id_pemilik, u.nama, p.id_kategori, COALESCE(k.nama, ''),
			p.judul, p.deskripsi, p.status, p.dibuat_pada, p.diperbarui_pada
		FROM proyek p
		INNER JOIN pengguna u ON u.id = p.id_pemilik
		LEFT JOIN kategori k ON k.id = p.id_kategori
		WHERE p.id = ?
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, id)
	p, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: proyek dengan id %d", domain.ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail proyek: %w", err)
	}
	return p, nil
}

func (r *projectRepository) Update(ctx context.Context, p *domain.Project) error {
	const query = `
		UPDATE proyek
		SET id_kategori = ?, judul = ?, deskripsi = ?, status = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, p.CategoryID, p.Title, p.Description, p.Status, p.ID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return domain.NewValidationError("id_kategori tidak ditemukan")
		}
		return fmt.Errorf("gagal update proyek: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected update proyek: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: proyek dengan id %d", domain.ErrNotFound, p.ID)
	}
	return nil
}

func (r *projectRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM proyek WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus proyek: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected delete proyek: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: proyek dengan id %d", domain.ErrNotFound, id)
	}
	return nil
}

// rowScanner memungkinkan scanProject dipakai ulang untuk *sql.Rows maupun *sql.Row.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanProject(scanner rowScanner) (*domain.Project, error) {
	var p domain.Project
	var categoryID sql.NullInt64

	err := scanner.Scan(
		&p.ID,
		&p.OwnerID,
		&p.OwnerName,
		&categoryID,
		&p.CategoryName,
		&p.Title,
		&p.Description,
		&p.Status,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if categoryID.Valid {
		val := categoryID.Int64
		p.CategoryID = &val
	}
	return &p, nil
}
