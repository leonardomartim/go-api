package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-api/model"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

type fakeProductUseCase struct {
	products []model.Product
	product  *model.Product
	err      error
}

func (fake *fakeProductUseCase) GetProducts(context.Context) ([]model.Product, error) {
	return fake.products, fake.err
}

func (fake *fakeProductUseCase) CreateProduct(_ context.Context, product model.Product) (model.Product, error) {
	if fake.err != nil {
		return model.Product{}, fake.err
	}
	product.ID = 7
	return product, nil
}

func (fake *fakeProductUseCase) GetProductByID(context.Context, int) (*model.Product, error) {
	return fake.product, fake.err
}

func TestCreateProduct(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		useCaseErr error
		wantStatus int
		wantBody   string
	}{
		{name: "created", body: `{"name":"Keyboard","price":99.9}`, wantStatus: http.StatusCreated, wantBody: `{"id_product":7,"name":"Keyboard","price":99.9}`},
		{name: "malformed JSON", body: `{"name":`, wantStatus: http.StatusBadRequest, wantBody: `{"message":"request body must be valid JSON"}`},
		{name: "unknown field", body: `{"name":"Keyboard","price":99.9,"color":"black"}`, wantStatus: http.StatusBadRequest, wantBody: `{"message":"request body must be valid JSON"}`},
		{name: "multiple values", body: `{"name":"Keyboard","price":99.9}{}`, wantStatus: http.StatusBadRequest, wantBody: `{"message":"request body must contain one JSON object"}`},
		{name: "validation error", body: `{"name":"","price":10}`, useCaseErr: usecase.ErrNameRequired, wantStatus: http.StatusBadRequest, wantBody: `{"message":"product name is required"}`},
		{name: "internal error", body: `{"name":"Keyboard","price":10}`, useCaseErr: errors.New("secret database error"), wantStatus: http.StatusInternalServerError, wantBody: `{"message":"internal server error"}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			controller := NewProductController(&fakeProductUseCase{err: test.useCaseErr})
			response := performRequest(http.MethodPost, "/product", test.body, controller.CreateProduct)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, test.wantStatus, response.Body.String())
			}
			if strings.TrimSpace(response.Body.String()) != test.wantBody {
				t.Fatalf("body = %s, want %s", response.Body.String(), test.wantBody)
			}
		})
	}
}

func TestGetProductByID(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		product    *model.Product
		err        error
		wantStatus int
	}{
		{name: "found", path: "/product/2", product: &model.Product{ID: 2, Name: "Mouse", Price: 25}, wantStatus: http.StatusOK},
		{name: "not found", path: "/product/99", err: usecase.ErrProductNotFound, wantStatus: http.StatusNotFound},
		{name: "not an integer", path: "/product/nope", wantStatus: http.StatusBadRequest},
		{name: "zero", path: "/product/0", wantStatus: http.StatusBadRequest},
		{name: "negative", path: "/product/-1", wantStatus: http.StatusBadRequest},
		{name: "internal error", path: "/product/2", err: errors.New("database error"), wantStatus: http.StatusInternalServerError},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			controller := NewProductController(&fakeProductUseCase{product: test.product, err: test.err})
			response := performRequest(http.MethodGet, test.path, "", controller.GetProductByID)
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, test.wantStatus, response.Body.String())
			}
		})
	}
}

func TestGetProducts(t *testing.T) {
	controller := NewProductController(&fakeProductUseCase{products: []model.Product{{ID: 1, Name: "Mouse", Price: 25}}})
	response := performRequest(http.MethodGet, "/products", "", controller.GetProducts)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if strings.TrimSpace(response.Body.String()) != `[{"id_product":1,"name":"Mouse","price":25}]` {
		t.Fatalf("unexpected body: %s", response.Body.String())
	}
}

func performRequest(method, path, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	switch method {
	case http.MethodPost:
		router.POST("/product", handler)
	case http.MethodGet:
		router.GET(pathPattern(path), handler)
	}
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func pathPattern(path string) string {
	if strings.HasPrefix(path, "/product/") {
		return "/product/:productId"
	}
	return path
}
