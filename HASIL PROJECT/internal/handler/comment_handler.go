package handler

import (
	"net/http"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/response"
	"taskflow-api/internal/service"
)

// CommentHandler menangani endpoint CRUD untuk komentar pada task.
type CommentHandler struct {
	service *service.CommentService
}

// NewCommentHandler membuat instance CommentHandler baru.
func NewCommentHandler(service *service.CommentService) *CommentHandler {
	return &CommentHandler{service: service}
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	taskID, err := parseIDParam(r, "taskID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	var input domain.CommentInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	comment, err := h.service.Create(r.Context(), actor.ID, actor.Role, taskID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "komentar berhasil ditambahkan", comment)
}

func (h *CommentHandler) ListByTask(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	taskID, err := parseIDParam(r, "taskID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	comments, err := h.service.GetByTaskID(r.Context(), actor.ID, actor.Role, taskID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "daftar komentar", comments)
}

func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	commentID, err := parseIDParam(r, "commentID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	var input domain.CommentInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	comment, err := h.service.Update(r.Context(), actor.ID, actor.Role, commentID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "komentar berhasil diperbarui", comment)
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	commentID, err := parseIDParam(r, "commentID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	if err := h.service.Delete(r.Context(), actor.ID, actor.Role, commentID); err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "komentar berhasil dihapus", nil)
}
