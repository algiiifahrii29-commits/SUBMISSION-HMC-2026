package service

import (
	"context"
	"strings"

	"taskflow-api/internal/domain"
)

// CategoryService menangani logika bisnis untuk kategori project.
type CategoryService struct {
	categories domain.CategoryRepository
}

// NewCategoryService membuat instance CategoryService baru.
func NewCategoryService(categories domain.CategoryRepository) *CategoryService {
	return &CategoryService{categories: categories}
}

func (s *CategoryService) Create(ctx context.Context, input domain.CategoryInput) (*domain.Category, error) {
	name := strings.TrimSpace(input.Name)
	if len(name) < 2 || len(name) > 80 {
		return nil, domain.NewValidationError("nama kategori harus antara 2 sampai 80 karakter")
	}

	cat := &domain.Category{
		Name:        name,
		Description: strings.TrimSpace(input.Description),
	}

	id, err := s.categories.Create(ctx, cat)
	if err != nil {
		return nil, err
	}
	return s.categories.FindByID(ctx, id)
}

func (s *CategoryService) GetAll(ctx context.Context) ([]domain.Category, error) {
	return s.categories.FindAll(ctx)
}

func (s *CategoryService) GetByID(ctx context.Context, id int64) (*domain.Category, error) {
	return s.categories.FindByID(ctx, id)
}

func (s *CategoryService) Update(ctx context.Context, id int64, input domain.CategoryInput) (*domain.Category, error) {
	name := strings.TrimSpace(input.Name)
	if len(name) < 2 || len(name) > 80 {
		return nil, domain.NewValidationError("nama kategori harus antara 2 sampai 80 karakter")
	}

	existing, err := s.categories.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	existing.Name = name
	existing.Description = strings.TrimSpace(input.Description)

	if err := s.categories.Update(ctx, existing); err != nil {
		return nil, err
	}
	return s.categories.FindByID(ctx, id)
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	return s.categories.Delete(ctx, id)
}
