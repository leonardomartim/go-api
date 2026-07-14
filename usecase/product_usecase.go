package usecase

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"go-api/model"
	"go-api/repository"
)

var (
	ErrProductNotFound = errors.New("product not found")
	ErrNameRequired    = errors.New("product name is required")
	ErrNameTooLong     = errors.New("product name must not exceed 255 characters")
	ErrInvalidPrice    = errors.New("product price must be a finite number greater than zero")
)

type productRepository interface {
	GetProducts(context.Context) ([]model.Product, error)
	CreateProduct(context.Context, model.Product) (int, error)
	GetProductByID(context.Context, int) (*model.Product, error)
}

// ProductUseCase contains product business rules.
type ProductUseCase struct {
	repository productRepository
}

func NewProductUseCase(repository productRepository) *ProductUseCase {
	return &ProductUseCase{repository: repository}
}

func (useCase *ProductUseCase) GetProducts(ctx context.Context) ([]model.Product, error) {
	products, err := useCase.repository.GetProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("get products: %w", err)
	}
	return products, nil
}

func (useCase *ProductUseCase) CreateProduct(ctx context.Context, product model.Product) (model.Product, error) {
	product.Name = strings.TrimSpace(product.Name)
	if product.Name == "" {
		return model.Product{}, ErrNameRequired
	}
	if len([]rune(product.Name)) > 255 {
		return model.Product{}, ErrNameTooLong
	}
	if product.Price <= 0 || math.IsNaN(product.Price) || math.IsInf(product.Price, 0) {
		return model.Product{}, ErrInvalidPrice
	}

	productID, err := useCase.repository.CreateProduct(ctx, product)
	if err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}
	product.ID = productID
	return product, nil
}

func (useCase *ProductUseCase) GetProductByID(ctx context.Context, id int) (*model.Product, error) {
	product, err := useCase.repository.GetProductByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrProductNotFound) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("get product %d: %w", id, err)
	}
	return product, nil
}
