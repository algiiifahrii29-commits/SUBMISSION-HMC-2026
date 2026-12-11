package handler

import (
	"net/http"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/response"
	"taskflow-api/internal/service"
)

// AuthHandler menangani endpoint registrasi, login, dan profil user.
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler membuat instance AuthHandler baru.
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input domain.RegisterInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	result, err := h.authService.Register(r.Context(), input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "registrasi berhasil", result)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input domain.LoginInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	result, err := h.authService.Login(r.Context(), input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "login berhasil", result)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	profile, err := h.authService.GetProfile(r.Context(), user.ID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "profil user", profile)
}
