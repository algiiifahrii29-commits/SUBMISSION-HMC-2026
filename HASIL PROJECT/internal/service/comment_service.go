package service

import (
	"context"
	"strings"

	"taskflow-api/internal/domain"
)

// CommentService menangani CRUD komentar pada suatu task.
type CommentService struct {
	comments domain.CommentRepository
	tasks    domain.TaskRepository
	projects domain.ProjectRepository
}

// NewCommentService membuat instance CommentService baru.
func NewCommentService(
	comments domain.CommentRepository,
	tasks domain.TaskRepository,
	projects domain.ProjectRepository,
) *CommentService {
	return &CommentService{
		comments: comments,
		tasks:    tasks,
		projects: projects,
	}
}

func (s *CommentService) Create(ctx context.Context, actorID int64, actorRole string, taskID int64, input domain.CommentInput) (*domain.TaskComment, error) {
	if err := s.ensureCanAccessTask(ctx, actorID, actorRole, taskID); err != nil {
		return nil, err
	}

	content := strings.TrimSpace(input.Content)
	if content == "" {
		return nil, domain.NewValidationError("isi komentar tidak boleh kosong")
	}

	id, err := s.comments.Create(ctx, &domain.TaskComment{
		TaskID:  taskID,
		UserID:  actorID,
		Content: content,
	})
	if err != nil {
		return nil, err
	}
	return s.comments.FindByID(ctx, id)
}

func (s *CommentService) GetByTaskID(ctx context.Context, actorID int64, actorRole string, taskID int64) ([]domain.TaskComment, error) {
	if err := s.ensureCanAccessTask(ctx, actorID, actorRole, taskID); err != nil {
		return nil, err
	}
	return s.comments.FindByTaskID(ctx, taskID)
}

func (s *CommentService) Update(ctx context.Context, actorID int64, actorRole string, commentID int64, input domain.CommentInput) (*domain.TaskComment, error) {
	existing, err := s.comments.FindByID(ctx, commentID)
	if err != nil {
		return nil, err
	}
	if !canAccessResource(actorID, actorRole, existing.UserID) {
		return nil, domain.ErrForbidden
	}

	content := strings.TrimSpace(input.Content)
	if content == "" {
		return nil, domain.NewValidationError("isi komentar tidak boleh kosong")
	}

	existing.Content = content
	if err := s.comments.Update(ctx, existing); err != nil {
		return nil, err
	}
	return s.comments.FindByID(ctx, commentID)
}

func (s *CommentService) Delete(ctx context.Context, actorID int64, actorRole string, commentID int64) error {
	existing, err := s.comments.FindByID(ctx, commentID)
	if err != nil {
		return err
	}
	if !canAccessResource(actorID, actorRole, existing.UserID) {
		return domain.ErrForbidden
	}
	return s.comments.Delete(ctx, commentID)
}

func (s *CommentService) ensureCanAccessTask(ctx context.Context, actorID int64, actorRole string, taskID int64) error {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	project, err := s.projects.FindByID(ctx, task.ProjectID)
	if err != nil {
		return err
	}
	if !canAccessResource(actorID, actorRole, project.OwnerID) {
		return domain.ErrForbidden
	}
	return nil
}
