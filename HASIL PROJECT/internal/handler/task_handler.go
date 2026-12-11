package handler

import (
	"net/http"

	"taskflow-api/internal/domain"
	"taskflow-api/internal/pkg/response"
	"taskflow-api/internal/service"
)

// TaskHandler menangani endpoint CRUD untuk task di dalam project.
type TaskHandler struct {
	service *service.TaskService
}

// NewTaskHandler membuat instance TaskHandler baru.
func NewTaskHandler(service *service.TaskService) *TaskHandler {
	return &TaskHandler{service: service}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	projectID, err := parseIDParam(r, "projectID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	var input domain.TaskInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	task, err := h.service.Create(r.Context(), actor.ID, actor.Role, projectID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "task berhasil dibuat", task)
}

func (h *TaskHandler) ListByProject(w http.ResponseWriter, r *http.Request) {
	actor, err := currentUser(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "user belum terautentikasi")
		return
	}

	projectID, err := parseIDParam(r, "projectID")
	if err != nil {
		response.HandleError(w, err)
		return
	}

	filter := domain.TaskFilter{
		ProjectID: projectID,
		Status:    r.URL.Query().Get("status"),
		Priority:  r.URL.Query().Get("prioritas"),
		Limit:     parseQueryInt(r, "limit", 20),
		Offset:    parseQueryInt(r, "offset", 0),
	}

	tasks, err := h.service.GetByProject(r.Context(), actor.ID, actor.Role, filter)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "daftar task", tasks)
}

func (h *TaskHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

	task, err := h.service.GetByID(r.Context(), actor.ID, actor.Role, taskID)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "detail task", task)
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var input domain.TaskInput
	if err := decodeJSON(r, &input); err != nil {
		response.HandleError(w, err)
		return
	}

	task, err := h.service.Update(r.Context(), actor.ID, actor.Role, taskID, input)
	if err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "task berhasil diperbarui", task)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.service.Delete(r.Context(), actor.ID, actor.Role, taskID); err != nil {
		response.HandleError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "task berhasil dihapus", nil)
}
