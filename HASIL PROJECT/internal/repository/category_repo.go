package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"taskflow-api/internal/domain"
)

type categoryRepository struct {
	db *sql.DB
}

// NewCategoryRepository membuat implementasi MySQL untuk domain.CategoryRepository.
func NewCategoryRepository(db *sql.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, cat *domain.Category) (int64, error) {
	const query = `
		INSERT INTO kategori (nama, deskripsi)
		VALUES (?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, cat.Name, cat.Description)
	if err != nil {
		if isDuplicateEntry(err) {
			return 0, fmt.Errorf("%w: nama kategori sudah ada", domain.ErrConflict)
		}
		return 0, fmt.Errorf("gagal membuat kategori: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mengambil id kategori: %w", err)
	}
	return id, nil
}

func (r *categoryRepository) FindAll(ctx context.Context) ([]domain.Category, error) {
	const query = `
		SELECT id, nama, deskripsi, dibuat_pada, diperbarui_pada
		FROM kategori
		ORDER BY nama ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar kategori: %w", err)
	}
	defer rows.Close()

	categories := make([]domain.Category, 0)
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("gagal membaca baris kategori: %w", err)
		}
		categories = append(categories, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi kategori: %w", err)
	}
	return categories, nil
}

func (r *categoryRepository) FindByID(ctx context.Context, id int64) (*domain.Category, error) {
	const query = `
		SELECT id, nama, deskripsi, dibuat_pada, diperbarui_pada
		FROM kategori
		WHERE id = ?
		LIMIT 1
	`
	var c domain.Category
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Description,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: kategori dengan id %d", domain.ErrNotFound, id)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail kategori: %w", err)
	}
	return &c, nil
}

func (r *categoryRepository) Update(ctx context.Context, cat *domain.Category) error {
	const query = `
		UPDATE kategori
		SET nama = ?, deskripsi = ?
		WHERE id = ?
	`
	res, err := r.db.ExecContext(ctx, query, cat.Name, cat.Description, cat.ID)
	if err != nil {
		if isDuplicateEntry(err) {
			return fmt.Errorf("%w: nama kategori sudah digunakan", domain.ErrConflict)
		}
		return fmt.Errorf("gagal update kategori: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected kategori: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: kategori dengan id %d", domain.ErrNotFound, cat.ID)
	}
	return nil
}

func (r *categoryRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM kategori WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus kategori: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal cek rows affected delete kategori: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: kategori dengan id %d", domain.ErrNotFound, id)
	}
	return nil
}
