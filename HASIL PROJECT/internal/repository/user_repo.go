package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"taskflow-api/internal/domain"
)

// isDuplicateEntry mengecek apakah error MySQL berasal dari pelanggaran UNIQUE constraint (kode 1062).
func isDuplicateEntry(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

// isForeignKeyViolation mengecek apakah error MySQL berasal dari FK constraint (kode 1451/1452).
func isForeignKeyViolation(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && (mysqlErr.Number == 1451 || mysqlErr.Number == 1452)
}

type userRepository struct {
	db *sql.DB
}

// NewUserRepository membuat implementasi MySQL untuk domain.UserRepository.
func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) (int64, error) {
	const query = `
		INSERT INTO pengguna (nama, email, kata_sandi_hash, peran)
		VALUES (?, ?, ?, ?)
	`
	res, err := r.db.ExecContext(ctx, query, user.Name, user.Email, user.PasswordHash, user.Role)
	if err != nil {
		if isDuplicateEntry(err) {
			return 0, fmt.Errorf("%w: email sudah terdaftar", domain.ErrConflict)
		}
		return 0, fmt.Errorf("gagal insert pengguna: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mengambil last insert id pengguna: %w", err)
	}
	return id, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	const query = `
		SELECT id, nama, email, kata_sandi_hash, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		WHERE email = ?
		LIMIT 1
	`
	return r.scanOne(ctx, query, email)
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	const query = `
		SELECT id, nama, email, kata_sandi_hash, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		WHERE id = ?
		LIMIT 1
	`
	return r.scanOne(ctx, query, id)
}

func (r *userRepository) Count(ctx context.Context) (int64, error) {
	const query = `SELECT COUNT(*) FROM pengguna`
	var total int64
	if err := r.db.QueryRowContext(ctx, query).Scan(&total); err != nil {
		return 0, fmt.Errorf("gagal menghitung jumlah pengguna: %w", err)
	}
	return total, nil
}

func (r *userRepository) scanOne(ctx context.Context, query string, arg any) (*domain.User, error) {
	var u domain.User
	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.PasswordHash,
		&u.Role,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: pengguna", domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("gagal query pengguna: %w", err)
	}
	return &u, nil
}
