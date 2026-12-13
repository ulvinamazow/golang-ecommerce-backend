package categoryservice

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/ulvinamazow/go-backend-project/internal/model"
	categoryrepository "github.com/ulvinamazow/go-backend-project/internal/repository/categoryRepository"
	"github.com/ulvinamazow/go-backend-project/internal/service"
)

type categoryServiceImpl struct {
	categoryRepo categoryrepository.CategoryRepository
}

func NewCategoryService(categoryRepo categoryrepository.CategoryRepository) CategoryService {
	return &categoryServiceImpl{categoryRepo: categoryRepo}
}

func (categoryserviceImpl *categoryServiceImpl) Create(ctx context.Context, category *model.Category) error {
	err := validateCategory(category)

	if err != nil {
		return fmt.Errorf("create category: %w", err)
	}

	if err := categoryserviceImpl.categoryRepo.Create(ctx, category); err != nil {
		return fmt.Errorf("create category: %w", err)
	}

	return nil
}

func (categoryserviceImpl *categoryServiceImpl) GetByID(ctx context.Context, id int64) (*model.Category, error) {
	if id <= 0 {
		return &model.Category{}, fmt.Errorf("get category: %w", service.ErrInvalidInput)
	}

	category, err := categoryserviceImpl.categoryRepo.GetByID(ctx, id)

	if err != nil {
		return &model.Category{}, fmt.Errorf("get category: %w", err)
	}

	return category, nil
}

func (categoryserviceImpl *categoryServiceImpl) Update(ctx context.Context, category *model.Category) error {
	err := validateCategory(category)
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}

	if err = categoryserviceImpl.categoryRepo.Update(ctx, category); err != nil {
		return fmt.Errorf("update category: %w", err)
	}

	return nil
}

func (categoryserviceImpl *categoryServiceImpl) Delete(ctx context.Context, categoryID, userID int64) error {
	if categoryID <= 0 {
		return fmt.Errorf("delete category: %w", service.ErrInvalidInput)
	}

	category, err := categoryserviceImpl.categoryRepo.GetByID(ctx, categoryID)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	if category.CreatedBy != userID {
		return fmt.Errorf("delete category: %w", service.ErrForbidden)
	}

	if err = categoryserviceImpl.categoryRepo.Delete(ctx, categoryID); err != nil {
		return fmt.Errorf("delete category: %w", err)
	}

	return nil
}

func (categoryserviceImpl *categoryServiceImpl) List(ctx context.Context, limit, offset int) ([]*model.Category, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	categories, err := categoryserviceImpl.categoryRepo.List(ctx, limit, offset)
	if err != nil {
		return []*model.Category{}, fmt.Errorf("list categories: %w", err)
	}

	return categories, nil
}

func (s *categoryServiceImpl) ExistsByName(ctx context.Context, name string) (bool, error) {
	name = strings.TrimSpace(name)

	nameLen := utf8.RuneCountInString(name)
	if nameLen < 2 || nameLen > 100 {
		return false, fmt.Errorf("%w: category name must be between 2 and 100 characters", service.ErrInvalidInput)
	}

	exists, err := s.categoryRepo.ExistsByName(ctx, name)
	if err != nil {
		return false, fmt.Errorf("failed to check category existence: %w", err)
	}

	return exists, nil
}

func validateCategory(category *model.Category) error {
	if category == nil {
		return fmt.Errorf("%w: category can not be empty", service.ErrInvalidInput)
	}

	if strings.TrimSpace(category.Name) == "" {
		return fmt.Errorf("%w: category name can not be empty", service.ErrInvalidInput)
	}

	if len(category.Name) < 2 && len(category.Name) > 30 {
		return fmt.Errorf("%w: category name is too long or too short", service.ErrInvalidInput)
	}

	return nil
}
