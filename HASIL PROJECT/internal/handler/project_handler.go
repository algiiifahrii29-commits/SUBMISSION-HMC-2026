package handler

import (
	"net/http"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/response"
	"taskflow-api/internal/service"
)

// ProjectHandler menangani endpoint CRUD untuk project.
type ProjectHandler struct {
	service *service.ProjectService
}

// NewProjectHandler membuat instance ProjectHandler baru.
func NewProjectHandler(service *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{service: service}
}

func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	var input domain.ProjectInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	project, err := h.service.Create(r.Context(), actor.ID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "project berhasil dibuat", project)
}

func (h *ProjectHandler) List(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	filter := domain.ProjectFilter{
		Status: r.URL.Query().Get("status"),
		Search: r.URL.Query().Get("cari"),
		Limit:  parseQueryInt(r, "limit", 20),
		Offset: parseQueryInt(r, "offset", 0),
	}

	projects, err := h.service.GetAll(r.Context(), actor.ID, actor.Role, filter)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "daftar project", projects)
}

func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	id, err := parseIDParam(r, "projectID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	project, err := h.service.GetByID(r.Context(), actor.ID, actor.Role, id)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "detail project", project)
}

func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	id, err := parseIDParam(r, "projectID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	var input domain.ProjectInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	project, err := h.service.Update(r.Context(), actor.ID, actor.Role, id, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "project berhasil diperbarui", project)
}

func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	id, err := parseIDParam(r, "projectID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), actor.ID, actor.Role, id); err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "project berhasil dihapus", nil)
}
