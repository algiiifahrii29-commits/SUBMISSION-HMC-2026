package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/jwtutil"

	"golang.org/x/crypto/bcrypt"
)

// AuthService menangani proses registrasi, login, dan pengambilan profil user.
type AuthService struct {
	users domain.UserRepository
	jwt   *jwtutil.Manager
}

// NewAuthService membuat instance AuthService baru.
func NewAuthService(users domain.UserRepository, jwt *jwtutil.Manager) *AuthService {
	return &AuthService{
		users: users,
		jwt:   jwt,
	}
}

// Register mendaftarkan user baru, mengenkripsi password dengan bcrypt,
// lalu langsung mengembalikan JWT access token.
// User pertama yang mendaftar otomatis diberi role "admin" agar memudahkan pengujian.
func (s *AuthService) Register(ctx context.Context, input domain.RegisterInput) (*domain.AuthResponse, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if len(name) < 2 || len(name) > 100 {
		return nil, domain.NewValidationError("nama harus antara 2 sampai 100 karakter")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, domain.NewValidationError("format email tidak valid")
	}
	if len(input.Password) < 6 {
		return nil, domain.NewValidationError("password minimal 6 karakter")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("gagal mengenkripsi password: %w", err)
	}

	role := domain.RoleMember
	totalUsers, err := s.users.Count(ctx)
	if err == nil && totalUsers == 0 {
		role = domain.RoleAdmin
	}

	user := &domain.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         role,
	}

	id, err := s.users.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	createdUser, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	token, err := s.jwt.GenerateToken(createdUser.ID, createdUser.Email, createdUser.Role)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		User:        createdUser,
	}, nil
}

// Login memverifikasi email & password lalu mengembalikan JWT token.
func (s *AuthService) Login(ctx context.Context, input domain.LoginInput) (*domain.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		return nil, domain.NewValidationError("email dan password wajib diisi")
	}

	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, fmt.Errorf("%w: email atau password salah", domain.ErrUnauthorized)
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, fmt.Errorf("%w: email atau password salah", domain.ErrUnauthorized)
	}

	token, err := s.jwt.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken: token,
		TokenType:   "Bearer",
		User:        user,
	}, nil
}

// GetProfile mengambil data user berdasarkan ID dari JWT claims.
func (s *AuthService) GetProfile(ctx context.Context, userID int64) (*domain.User, error) {
	return s.users.FindByID(ctx, userID)
}
