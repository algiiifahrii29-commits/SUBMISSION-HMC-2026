package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/jwtutil"
)

// mockUserRepo adalah implementasi tiruan (in-memory) dari domain.UserRepository untuk unit test.
type mockUserRepo struct {
	users  map[int64]*domain.User
	nextID int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:  make(map[int64]*domain.User),
		nextID: 1,
	}
}

func (m *mockUserRepo) Create(_ context.Context, user *domain.User) (int64, error) {
	for _, existing := range m.users {
		if existing.Email == user.Email {
			return 0, domain.ErrConflict
		}
	}
	id := m.nextID
	m.nextID++
	copyUser := *user
	copyUser.ID = id
	copyUser.CreatedAt = time.Now()
	copyUser.UpdatedAt = time.Now()
	m.users[id] = &copyUser
	return id, nil
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			copyUser := *u
			return &copyUser, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockUserRepo) FindByID(_ context.Context, id int64) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	copyUser := *u
	return &copyUser, nil
}

func (m *mockUserRepo) Count(_ context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

func TestAuthServiceRegisterAndLogin(t *testing.T) {
	repo := newMockUserRepo()
	jwtMgr := jwtutil.NewManager("test-secret-key-minimum-16-chars", time.Hour)
	svc := NewAuthService(repo, jwtMgr)
	ctx := context.Background()

	// 1. User pertama otomatis menjadi admin
	res1, err := svc.Register(ctx, domain.RegisterInput{
		Name:     "Admin Pertama",
		Email:    "admin@taskflow.test",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register user pertama gagal: %v", err)
	}
	if res1.User.Role != domain.RoleAdmin {
		t.Fatalf("user pertama seharusnya admin, dapat: %s", res1.User.Role)
	}
	if res1.AccessToken == "" {
		t.Fatal("access_token tidak boleh kosong")
	}

	// 2. User kedua otomatis menjadi member
	res2, err := svc.Register(ctx, domain.RegisterInput{
		Name:     "Member Kedua",
		Email:    "member@taskflow.test",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register user kedua gagal: %v", err)
	}
	if res2.User.Role != domain.RoleMember {
		t.Fatalf("user kedua seharusnya member, dapat: %s", res2.User.Role)
	}

	// 3. Email duplikat harus menghasilkan ErrConflict
	_, err = svc.Register(ctx, domain.RegisterInput{
		Name:     "Duplikat",
		Email:    "admin@taskflow.test",
		Password: "password123",
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("seharusnya ErrConflict, dapat: %v", err)
	}

	// 4. Login sukses
	loginRes, err := svc.Login(ctx, domain.LoginInput{
		Email:    "admin@taskflow.test",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("login seharusnya berhasil: %v", err)
	}
	if loginRes.AccessToken == "" {
		t.Fatal("token login tidak boleh kosong")
	}

	// 5. Login password salah harus ErrUnauthorized
	_, err = svc.Login(ctx, domain.LoginInput{
		Email:    "admin@taskflow.test",
		Password: "salah-password",
	})
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("seharusnya ErrUnauthorized, dapat: %v", err)
	}
}
