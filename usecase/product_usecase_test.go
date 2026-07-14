package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go-api/model"
	"go-api/repository"
)

type fakeProductRepository struct {
	products       []model.Product
	product        *model.Product
	createdID      int
	err            error
	createdProduct model.Product
}

func (fake *fakeProductRepository) GetProducts(context.Context) ([]model.Product, error) {
	return fake.products, fake.err
}

func (fake *fakeProductRepository) CreateProduct(_ context.Context, product model.Product) (int, error) {
	fake.createdProduct = product
	return fake.createdID, fake.err
}

func (fake *fakeProductRepository) GetProductByID(context.Context, int) (*model.Product, error) {
	return fake.product, fake.err
}

func TestCreateProduct(t *testing.T) {
	tests := []struct {
		name        string
		product     model.Product
		expectedErr error
	}{
		{name: "valid", product: model.Product{Name: "  Keyboard  ", Price: 99.9}},
		{name: "missing name", product: model.Product{Price: 10}, expectedErr: ErrNameRequired},
		{name: "name too long", product: model.Product{Name: strings.Repeat("a", 256), Price: 10}, expectedErr: ErrNameTooLong},
		{name: "zero price", product: model.Product{Name: "Keyboard"}, expectedErr: ErrInvalidPrice},
		{name: "negative price", product: model.Product{Name: "Keyboard", Price: -1}, expectedErr: ErrInvalidPrice},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &fakeProductRepository{createdID: 42}
			useCase := NewProductUseCase(fake)
			product, err := useCase.CreateProduct(context.Background(), test.product)
			if !errors.Is(err, test.expectedErr) {
				t.Fatalf("CreateProduct() error = %v, want %v", err, test.expectedErr)
			}
			if test.expectedErr != nil {
				return
			}
			if product.ID != 42 || product.Name != "Keyboard" {
				t.Fatalf("CreateProduct() = %#v, want ID 42 and trimmed name", product)
			}
			if fake.createdProduct.Name != "Keyboard" {
				t.Fatalf("repository received name %q, want trimmed name", fake.createdProduct.Name)
			}
		})
	}
}

func TestGetProductByIDMapsNotFound(t *testing.T) {
	useCase := NewProductUseCase(&fakeProductRepository{err: repository.ErrProductNotFound})
	_, err := useCase.GetProductByID(context.Background(), 100)
	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("GetProductByID() error = %v, want %v", err, ErrProductNotFound)
	}
}

func TestGetProductsWrapsRepositoryError(t *testing.T) {
	repositoryError := errors.New("database unavailable")
	useCase := NewProductUseCase(&fakeProductRepository{err: repositoryError})
	_, err := useCase.GetProducts(context.Background())
	if !errors.Is(err, repositoryError) {
		t.Fatalf("GetProducts() error = %v, want wrapped repository error", err)
	}
}
