package domain

import (
	"context"
	"time"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "anggota"
)

// User merepresentasikan entitas tabel `pengguna`.
// Tag `json:"-"` pada PasswordHash mencegah hash kata sandi bocor ke response JSON.
type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"nama"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"peran"`
	CreatedAt    time.Time `json:"dibuat_pada"`
	UpdatedAt    time.Time `json:"diperbarui_pada"`
}

// RegisterInput adalah DTO (Data Transfer Object) untuk pendaftaran akun baru.
type RegisterInput struct {
	Name     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"kata_sandi"`
}

// LoginInput adalah DTO untuk login pengguna.
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"kata_sandi"`
}

// AuthResponse dikembalikan setelah login/register berhasil.
type AuthResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	User        *User  `json:"pengguna"`
}

// UserRepository mendefinisikan kontrak akses data untuk tabel `pengguna`.
type UserRepository interface {
	Create(ctx context.Context, user *User) (int64, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id int64) (*User, error)
	Count(ctx context.Context) (int64, error)
}
