package handler

import (
	"net/http"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/response"
	"taskflow-api/internal/service"
)

// CategoryHandler menangani endpoint CRUD untuk kategori project.
type CategoryHandler struct {
	service *service.CategoryService
}

// NewCategoryHandler membuat instance CategoryHandler baru.
func NewCategoryHandler(service *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input domain.CategoryInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	cat, err := h.service.Create(r.Context(), input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "kategori berhasil dibuat", cat)
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.service.GetAll(r.Context())
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "daftar kategori", categories)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "categoryID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	cat, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "detail kategori", cat)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "categoryID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	var input domain.CategoryInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	cat, err := h.service.Update(r.Context(), id, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "kategori berhasil diperbarui", cat)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "categoryID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "kategori berhasil dihapus", nil)
}
