package service

import (
	"context"
	"strings"
	"time"

	"taskflow-api/internal/domain"
)

var (
	validTaskPriorities = map[string]bool{
		domain.TaskPriorityLow:    true,
		domain.TaskPriorityMedium: true,
		domain.TaskPriorityHigh:   true,
	}
	validTaskStatuses = map[string]bool{
		domain.TaskStatusTodo:       true,
		domain.TaskStatusInProgress: true,
		domain.TaskStatusDone:       true,
	}
)

// TaskService menangani CRUD task di dalam sebuah project beserta validasi & otorisasi.
type TaskService struct {
	tasks    domain.TaskRepository
	projects domain.ProjectRepository
	users    domain.UserRepository
}

// NewTaskService membuat instance TaskService baru.
func NewTaskService(
	tasks domain.TaskRepository,
	projects domain.ProjectRepository,
	users domain.UserRepository,
) *TaskService {
	return &TaskService{
		tasks:    tasks,
		projects: projects,
		users:    users,
	}
}

func (s *TaskService) Create(ctx context.Context, actorID int64, actorRole string, projectID int64, input domain.TaskInput) (*domain.Task, error) {
	project, err := s.projects.FindByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !canAccessResource(actorID, actorRole, project.OwnerID) {
		return nil, domain.ErrForbidden
	}

	title := strings.TrimSpace(input.Title)
	if len(title) < 3 || len(title) > 150 {
		return nil, domain.NewValidationError("judul task harus antara 3 sampai 150 karakter")
	}

	priority := strings.TrimSpace(input.Priority)
	if priority == "" {
		priority = domain.TaskPriorityMedium
	}
	if !validTaskPriorities[priority] {
		return nil, domain.NewValidationError("prioritas harus salah satu dari: rendah, sedang, tinggi")
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = domain.TaskStatusTodo
	}
	if !validTaskStatuses[status] {
		return nil, domain.NewValidationError("status harus salah satu dari: belum_dikerjakan, sedang_dikerjakan, selesai")
	}

	dueDate, err := parseOptionalDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	if input.AssigneeID != nil {
		if _, err := s.users.FindByID(ctx, *input.AssigneeID); err != nil {
			return nil, domain.NewValidationError("id_penanggung_jawab %d tidak ditemukan", *input.AssigneeID)
		}
	}

	task := &domain.Task{
		ProjectID:   projectID,
		AssigneeID:  input.AssigneeID,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Priority:    priority,
		Status:      status,
		DueDate:     dueDate,
	}

	id, err := s.tasks.Create(ctx, task)
	if err != nil {
		return nil, err
	}

	return s.tasks.FindByID(ctx, id)
}

func (s *TaskService) GetByProject(ctx context.Context, actorID int64, actorRole string, filter domain.TaskFilter) ([]domain.Task, error) {
	project, err := s.projects.FindByID(ctx, filter.ProjectID)
	if err != nil {
		return nil, err
	}
	if !canAccessResource(actorID, actorRole, project.OwnerID) {
		return nil, domain.ErrForbidden
	}

	if filter.Status != "" && !validTaskStatuses[filter.Status] {
		return nil, domain.NewValidationError("filter status task tidak valid")
	}
	if filter.Priority != "" && !validTaskPriorities[filter.Priority] {
		return nil, domain.NewValidationError("filter prioritas tugas tidak valid")
	}

	return s.tasks.FindAll(ctx, filter)
}

func (s *TaskService) GetByID(ctx context.Context, actorID int64, actorRole string, taskID int64) (*domain.Task, error) {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	project, err := s.projects.FindByID(ctx, task.ProjectID)
	if err != nil {
		return nil, err
	}
	if !canAccessResource(actorID, actorRole, project.OwnerID) {
		return nil, domain.ErrForbidden
	}
	return task, nil
}

func (s *TaskService) Update(ctx context.Context, actorID int64, actorRole string, taskID int64, input domain.TaskInput) (*domain.Task, error) {
	existing, err := s.GetByID(ctx, actorID, actorRole, taskID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(input.Title)
	if len(title) < 3 || len(title) > 150 {
		return nil, domain.NewValidationError("judul task harus antara 3 sampai 150 karakter")
	}

	priority := strings.TrimSpace(input.Priority)
	if priority == "" {
		priority = existing.Priority
	}
	if !validTaskPriorities[priority] {
		return nil, domain.NewValidationError("prioritas harus salah satu dari: rendah, sedang, tinggi")
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = existing.Status
	}
	if !validTaskStatuses[status] {
		return nil, domain.NewValidationError("status harus salah satu dari: belum_dikerjakan, sedang_dikerjakan, selesai")
	}

	dueDate, err := parseOptionalDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	if input.AssigneeID != nil {
		if _, err := s.users.FindByID(ctx, *input.AssigneeID); err != nil {
			return nil, domain.NewValidationError("id_penanggung_jawab %d tidak ditemukan", *input.AssigneeID)
		}
	}

	existing.AssigneeID = input.AssigneeID
	existing.Title = title
	existing.Description = strings.TrimSpace(input.Description)
	existing.Priority = priority
	existing.Status = status
	existing.DueDate = dueDate

	if err := s.tasks.Update(ctx, existing); err != nil {
		return nil, err
	}

	return s.tasks.FindByID(ctx, taskID)
}

func (s *TaskService) Delete(ctx context.Context, actorID int64, actorRole string, taskID int64) error {
	if _, err := s.GetByID(ctx, actorID, actorRole, taskID); err != nil {
		return err
	}

	return s.tasks.Delete(ctx, taskID)
}

func parseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return nil, domain.NewValidationError("format tenggat_waktu harus YYYY-MM-DD (contoh: 2026-12-31)")
	}
	return &parsed, nil
}
