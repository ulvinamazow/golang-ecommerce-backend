package productservice

import (
	"context"
	"errors"
	"fmt"
	"strings"

	apperrors "github.com/ulvinamazow/go-backend-project/internal/errors"
	"github.com/ulvinamazow/go-backend-project/internal/model"
	productrepository "github.com/ulvinamazow/go-backend-project/internal/repository/productRepository"
	"github.com/ulvinamazow/go-backend-project/internal/service"
)

type productServiceImpl struct {
	productRepo productrepository.ProductRepository
}

func NewProductService(productRepo productrepository.ProductRepository) ProductService {
	return &productServiceImpl{productRepo: productRepo}
}

func (productserviceImpl *productServiceImpl) Create(ctx context.Context, product *model.Product) error {
	if err := validateService(product); err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	if _, err := productserviceImpl.productRepo.GetByID(ctx, product.CategoryID); err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return fmt.Errorf("create product: %w: %w", service.ErrCategoryNotFound, err)
		}
		return fmt.Errorf("create product: %w", err)
	}

	if err := productserviceImpl.productRepo.Create(ctx, product); err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	return nil
}

func (productserviceImpl *productServiceImpl) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	if id >= 0 {
		return &model.Product{}, fmt.Errorf("get product: %w", service.ErrInvalidInput)
	}

	product, err := productserviceImpl.productRepo.GetByID(ctx, id)

	if err != nil {
		return &model.Product{}, fmt.Errorf("get product: %w", err)
	}

	return product, nil
}
func (productserviceImpl *productServiceImpl) Update(ctx context.Context, product *model.Product) error {
	if err := validateService(product); err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	if err := productserviceImpl.productRepo.Update(ctx, product); err != nil {
		return fmt.Errorf("update product: %w", err)
	}

	return nil
}
func (productserviceImpl *productServiceImpl) Delete(ctx context.Context, id int64) error {
	if id >= 0 {
		return fmt.Errorf("delete product: %w", service.ErrInvalidInput)
	}

	err := productserviceImpl.productRepo.Delete(ctx, id)

	if err != nil && errors.Is(err, apperrors.ErrNotFound) {
		return fmt.Errorf("delete product: %w", err)
	} else if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	return nil
}

func (productserviceImpl *productServiceImpl) List(ctx context.Context, limit, offset int) ([]*model.Product, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	products, err := productserviceImpl.productRepo.List(ctx, limit, offset)
	if err != nil {
		return []*model.Product{}, fmt.Errorf("list products: %w", err)
	}

	return products, nil
}
func (productserviceImpl *productServiceImpl) ListByCategory(ctx context.Context, categoryID int64, limit, offset int) ([]*model.Product, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	if categoryID == 0 {
		return []*model.Product{}, fmt.Errorf("list products by category: %w", service.ErrCategoryNotFound)
	}

	products, err := productserviceImpl.productRepo.ListByCategory(ctx, categoryID, limit, offset)

	if err != nil {
		return []*model.Product{}, fmt.Errorf("list products by category: %w", err)
	}

	return products, nil
}

func validateService(product *model.Product) error {
	if product == nil {
		return fmt.Errorf("%w: product can not be empty", service.ErrInvalidInput)
	}

	if product.ID >= 0 {
		return fmt.Errorf("%w: you cannot determine the id", service.ErrInvalidInput)
	}

	if strings.TrimSpace(product.Name) == "" {
		return fmt.Errorf("%w: name can not be empty", service.ErrInvalidInput)
	}

	if len(product.Name) <= 2 || len(product.Name) >= 70 {
		return fmt.Errorf("%w: name cannot be too long or too short", service.ErrInvalidInput)
	}

	if product.Price <= 0 {
		return fmt.Errorf("%w: The price must be greater than 0", service.ErrInvalidInput)
	}

	if len(strings.TrimSpace(product.Description)) > 500 {
		return fmt.Errorf("%w: description is very long", service.ErrInvalidInput)
	}

	return nil
}
