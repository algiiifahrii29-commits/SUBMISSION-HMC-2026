package service

import (
	"context"
	"strings"

	"taskflow-api/internal/domain"
)

var validProjectStatuses = map[string]bool{
	domain.ProjectStatusActive:    true,
	domain.ProjectStatusCompleted: true,
	domain.ProjectStatusArchived:  true,
}

// ProjectService menangani CRUD project, validasi, dan otorisasi kepemilikan.
type ProjectService struct {
	projects   domain.ProjectRepository
	categories domain.CategoryRepository
}

// NewProjectService membuat instance ProjectService baru.
func NewProjectService(
	projects domain.ProjectRepository,
	categories domain.CategoryRepository,
) *ProjectService {
	return &ProjectService{
		projects:   projects,
		categories: categories,
	}
}

func (s *ProjectService) Create(ctx context.Context, actorID int64, input domain.ProjectInput) (*domain.Project, error) {
	title := strings.TrimSpace(input.Title)
	if len(title) < 3 || len(title) > 150 {
		return nil, domain.NewValidationError("judul project harus antara 3 sampai 150 karakter")
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = domain.ProjectStatusActive
	}
	if !validProjectStatuses[status] {
		return nil, domain.NewValidationError("status proyek harus salah satu dari: aktif, selesai, arsip")
	}

	if input.CategoryID != nil {
		if _, err := s.categories.FindByID(ctx, *input.CategoryID); err != nil {
			return nil, domain.NewValidationError("kategori dengan id %d tidak ditemukan", *input.CategoryID)
		}
	}

	project := &domain.Project{
		OwnerID:     actorID,
		CategoryID:  input.CategoryID,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Status:      status,
	}

	id, err := s.projects.Create(ctx, project)
	if err != nil {
		return nil, err
	}

	return s.projects.FindByID(ctx, id)
}

func (s *ProjectService) GetAll(ctx context.Context, actorID int64, actorRole string, filter domain.ProjectFilter) ([]domain.Project, error) {
	if filter.Status != "" && !validProjectStatuses[filter.Status] {
		return nil, domain.NewValidationError("filter status tidak valid")
	}
	// Member hanya melihat project miliknya; admin dapat melihat semua project.
	if actorRole != domain.RoleAdmin {
		filter.OwnerID = actorID
	}
	return s.projects.FindAll(ctx, filter)
}

func (s *ProjectService) GetByID(ctx context.Context, actorID int64, actorRole string, id int64) (*domain.Project, error) {
	project, err := s.projects.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !canAccessResource(actorID, actorRole, project.OwnerID) {
		return nil, domain.ErrForbidden
	}
	return project, nil
}

func (s *ProjectService) Update(ctx context.Context, actorID int64, actorRole string, id int64, input domain.ProjectInput) (*domain.Project, error) {
	existing, err := s.GetByID(ctx, actorID, actorRole, id)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(input.Title)
	if len(title) < 3 || len(title) > 150 {
		return nil, domain.NewValidationError("judul project harus antara 3 sampai 150 karakter")
	}

	status := strings.TrimSpace(input.Status)
	if status == "" {
		status = existing.Status
	}
	if !validProjectStatuses[status] {
		return nil, domain.NewValidationError("status proyek harus salah satu dari: aktif, selesai, arsip")
	}

	if input.CategoryID != nil {
		if _, err := s.categories.FindByID(ctx, *input.CategoryID); err != nil {
			return nil, domain.NewValidationError("kategori dengan id %d tidak ditemukan", *input.CategoryID)
		}
	}

	existing.CategoryID = input.CategoryID
	existing.Title = title
	existing.Description = strings.TrimSpace(input.Description)
	existing.Status = status

	if err := s.projects.Update(ctx, existing); err != nil {
		return nil, err
	}

	return s.projects.FindByID(ctx, id)
}

func (s *ProjectService) Delete(ctx context.Context, actorID int64, actorRole string, id int64) error {
	if _, err := s.GetByID(ctx, actorID, actorRole, id); err != nil {
		return err
	}

	return s.projects.Delete(ctx, id)
}
