package middleware

import (
	"context"
	"net/http"
	"strings"

	"taskflow-api/internal/pkg/jwtutil"
	"taskflow-api/internal/pkg/response"
)

type contextKey string

const userContextKey contextKey = "auth_user"

// AuthUser menyimpan identitas user yang sudah terverifikasi dari JWT token.
type AuthUser struct {
	ID    int64
	Email string
	Role  string
}

// Authenticate memverifikasi header "Authorization: Bearer <token>" pada setiap request terproteksi.
func Authenticate(jwtManager *jwtutil.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "header Authorization wajib disertakan")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				response.Error(w, http.StatusUnauthorized, "format Authorization harus: Bearer <token>")
				return
			}

			claims, err := jwtManager.VerifyToken(strings.TrimSpace(parts[1]))
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "token tidak valid atau sudah kadaluarsa")
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, AuthUser{
				ID:    claims.UserID,
				Email: claims.Email,
				Role:  claims.Role,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole membatasi akses endpoint hanya untuk role tertentu (misal: "admin").
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
				return
			}
			if !allowed[user.Role] {
				response.Error(w, http.StatusForbidden, "akses ditolak: role anda tidak diizinkan")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserFromContext mengambil AuthUser yang disimpan oleh middleware Authenticate.
func UserFromContext(ctx context.Context) (AuthUser, bool) {
	user, ok := ctx.Value(userContextKey).(AuthUser)
	return user, ok
}
