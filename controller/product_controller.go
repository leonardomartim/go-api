package controller

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"go-api/model"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

type productUseCase interface {
	GetProducts(context.Context) ([]model.Product, error)
	CreateProduct(context.Context, model.Product) (model.Product, error)
	GetProductByID(context.Context, int) (*model.Product, error)
}

// ProductController translates product HTTP requests and responses.
type ProductController struct {
	productUseCase productUseCase
}

func NewProductController(useCase productUseCase) *ProductController {
	return &ProductController{productUseCase: useCase}
}

func (controller *ProductController) GetProducts(ctx *gin.Context) {
	products, err := controller.productUseCase.GetProducts(ctx.Request.Context())
	if err != nil {
		logInternalError(ctx, err)
		respondError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}
	ctx.JSON(http.StatusOK, products)
}

func (controller *ProductController) CreateProduct(ctx *gin.Context) {
	var product model.Product
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&product); err != nil {
		respondError(ctx, http.StatusBadRequest, "request body must be valid JSON")
		return
	}
	if err := ensureSingleJSONValue(decoder); err != nil {
		respondError(ctx, http.StatusBadRequest, "request body must contain one JSON object")
		return
	}

	insertedProduct, err := controller.productUseCase.CreateProduct(ctx.Request.Context(), product)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrNameRequired), errors.Is(err, usecase.ErrNameTooLong), errors.Is(err, usecase.ErrInvalidPrice):
			respondError(ctx, http.StatusBadRequest, err.Error())
		default:
			logInternalError(ctx, err)
			respondError(ctx, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	ctx.JSON(http.StatusCreated, insertedProduct)
}

func (controller *ProductController) GetProductByID(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("productId"))
	if err != nil || id <= 0 {
		respondError(ctx, http.StatusBadRequest, "product ID must be a positive integer")
		return
	}

	product, err := controller.productUseCase.GetProductByID(ctx.Request.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrProductNotFound) {
			respondError(ctx, http.StatusNotFound, "product not found")
			return
		}
		logInternalError(ctx, err)
		respondError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	ctx.JSON(http.StatusOK, product)
}

func ensureSingleJSONValue(decoder *json.Decoder) error {
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after JSON object")
	}
	return nil
}

func respondError(ctx *gin.Context, status int, message string) {
	ctx.JSON(status, model.Response{Message: message})
}

func logInternalError(ctx *gin.Context, err error) {
	slog.Error("request failed", "method", ctx.Request.Method, "path", ctx.Request.URL.Path, "error", err)
}
