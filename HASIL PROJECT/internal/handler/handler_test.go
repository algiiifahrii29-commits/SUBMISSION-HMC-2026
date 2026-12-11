package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/handler"
	"taskflow-api/internal/pkg/jwtutil"
	"taskflow-api/internal/router"
	"taskflow-api/internal/service"
)

type stubUserRepo struct {
	users  map[int64]*domain.User
	nextID int64
}

func (s *stubUserRepo) Create(_ context.Context, user *domain.User) (int64, error) {
	for _, u := range s.users {
		if u.Email == user.Email {
			return 0, domain.ErrConflict
		}
	}
	id := s.nextID
	s.nextID++
	cp := *user
	cp.ID = id
	s.users[id] = &cp
	return id, nil
}

func (s *stubUserRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range s.users {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (s *stubUserRepo) FindByID(_ context.Context, id int64) (*domain.User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (s *stubUserRepo) Count(_ context.Context) (int64, error) {
	return int64(len(s.users)), nil
}

func TestHealthAndAuthEndpoints(t *testing.T) {
	jwtMgr := jwtutil.NewManager("integration-test-secret-key-1234", time.Hour)
	userRepo := &stubUserRepo{users: make(map[int64]*domain.User), nextID: 1}
	authSvc := service.NewAuthService(userRepo, jwtMgr)

	r := router.New(jwtMgr, router.Handlers{
		Auth: handler.NewAuthHandler(authSvc),
	})

	// 1. Test /health
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, ingin 200", rec.Code)
	}

	// 2. Test /api/v1/auth/me tanpa token -> 401
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/v1/auth/me tanpa token status = %d, ingin 401", rec.Code)
	}

	// 3. Test Register
	body := `{"nama":"Tester","email":"tester@example.com","kata_sandi":"password123"}`
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/auth/register status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var registerResp struct {
		Success bool `json:"success"`
		Data    struct {
			AccessToken string `json:"access_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &registerResp); err != nil {
		t.Fatalf("gagal decode response register: %v", err)
	}
	if registerResp.Data.AccessToken == "" {
		t.Fatal("access_token kosong setelah register")
	}

	// 4. Test /api/v1/auth/me dengan token valid -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+registerResp.Data.AccessToken)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me dengan token valid status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
