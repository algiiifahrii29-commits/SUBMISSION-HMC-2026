package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config menyimpan seluruh konfigurasi aplikasi yang diambil dari environment variable.
type Config struct {
	AppPort    string
	AppEnv     string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	JWTExpiry  time.Duration
}

// Load membaca file .env (jika ada) lalu memetakan nilainya ke struct Config.
func Load() (*Config, error) {
	// Abaikan error jika file .env tidak ada (misal env diset langsung di OS/Docker).
	_ = godotenv.Load()

	expiryHours, err := strconv.Atoi(getEnv("JWT_EXPIRES_HOURS", "24"))
	if err != nil || expiryHours <= 0 {
		expiryHours = 24
	}

	cfg := &Config{
		AppPort:    getEnv("APP_PORT", "8080"),
		AppEnv:     getEnv("APP_ENV", "development"),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "taskflow_db"),
		JWTSecret:  getEnv("JWT_SECRET", "dev-secret-key-please-change-in-production"),
		JWTExpiry:  time.Duration(expiryHours) * time.Hour,
	}

	if len(cfg.JWTSecret) < 16 {
		return nil, fmt.Errorf("JWT_SECRET harus minimal 16 karakter")
	}

	return cfg, nil
}

// DSN menghasilkan Data Source Name untuk driver go-sql-driver/mysql.
// parseTime=true wajib agar kolom TIMESTAMP/DATE MySQL otomatis diparsing ke time.Time Go.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true&loc=Local&charset=utf8mb4",
		c.DBUser,
		c.DBPassword,
		c.DBHost,
		c.DBPort,
		c.DBName,
	)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
