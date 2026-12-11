package jwtutil

import (
	"testing"
	"time"
)

func TestGenerateAndVerifyToken(t *testing.T) {
	mgr := NewManager("super-secret-key-for-testing-1234", time.Hour)

	token, err := mgr.GenerateToken(42, "budi@example.com", "admin")
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	claims, err := mgr.VerifyToken(token)
	if err != nil {
		t.Fatalf("VerifyToken gagal: %v", err)
	}

	if claims.UserID != 42 || claims.Email != "budi@example.com" || claims.Role != "admin" {
		t.Fatalf("claims tidak sesuai: %+v", claims)
	}
}

func TestVerifyTokenInvalidSecret(t *testing.T) {
	mgr1 := NewManager("secret-pertama-1234567890", time.Hour)
	mgr2 := NewManager("secret-berbeda-0987654321", time.Hour)

	token, err := mgr1.GenerateToken(1, "user@example.com", "member")
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	if _, err := mgr2.VerifyToken(token); err == nil {
		t.Fatal("seharusnya VerifyToken gagal jika secret berbeda")
	}
}

func TestVerifyTokenExpired(t *testing.T) {
	mgr := NewManager("super-secret-key-for-testing-1234", -time.Minute)

	token, err := mgr.GenerateToken(1, "expired@example.com", "member")
	if err != nil {
		t.Fatalf("GenerateToken gagal: %v", err)
	}

	if _, err := mgr.VerifyToken(token); err == nil {
		t.Fatal("seharusnya token yang sudah expired ditolak")
	}
}
