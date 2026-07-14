package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go-api/model"
)

// ErrProductNotFound indicates that no product exists for the requested ID.
var ErrProductNotFound = errors.New("product not found")

// ProductRepository stores products in PostgreSQL.
type ProductRepository struct {
	connection *sql.DB
}

func NewProductRepository(connection *sql.DB) *ProductRepository {
	return &ProductRepository{connection: connection}
}

func (repository *ProductRepository) GetProducts(ctx context.Context) ([]model.Product, error) {
	const query = `SELECT id, product_name, price FROM product ORDER BY id`
	rows, err := repository.connection.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var product model.Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Price); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (repository *ProductRepository) CreateProduct(ctx context.Context, product model.Product) (int, error) {
	const query = `INSERT INTO product (product_name, price) VALUES ($1, $2) RETURNING id`
	var id int
	if err := repository.connection.QueryRowContext(ctx, query, product.Name, product.Price).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert product: %w", err)
	}
	return id, nil
}

func (repository *ProductRepository) GetProductByID(ctx context.Context, id int) (*model.Product, error) {
	const query = `SELECT id, product_name, price FROM product WHERE id = $1`
	var product model.Product
	if err := repository.connection.QueryRowContext(ctx, query, id).Scan(&product.ID, &product.Name, &product.Price); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrProductNotFound
		}
		return nil, fmt.Errorf("query product %d: %w", id, err)
	}
	return &product, nil
}
