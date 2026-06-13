package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ecommerce/product-service/internal/domain/entity"
	"github.com/ecommerce/product-service/internal/domain/repository"
	"github.com/ecommerce/product-service/pkg/apperrors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{pool: pool}
}

func (r *ProductRepository) Create(ctx context.Context, p *entity.Product) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO products (id, seller_id, category_id, name, description, sku, price, currency, stock, image_urls, tags, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		p.ID, p.SellerID, p.CategoryID, p.Name, p.Description, p.SKU,
		p.Price, p.Currency, p.Stock, p.ImageURLs, p.Tags, string(p.Status),
		p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

func (r *ProductRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Product, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, seller_id, category_id, name, description, sku, price, currency,
		       stock, image_urls, tags, status, created_at, updated_at, deleted_at
		FROM products WHERE id = $1 AND deleted_at IS NULL`, id)

	p, err := scanProduct(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound("product")
		}
		return nil, fmt.Errorf("find product: %w", err)
	}
	return p, nil
}

func (r *ProductRepository) FindBySKU(ctx context.Context, sku string) (*entity.Product, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, seller_id, category_id, name, description, sku, price, currency,
		       stock, image_urls, tags, status, created_at, updated_at, deleted_at
		FROM products WHERE sku = $1 AND deleted_at IS NULL`, sku)

	p, err := scanProduct(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperrors.ErrNotFound("product")
		}
		return nil, fmt.Errorf("find product by sku: %w", err)
	}
	return p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *entity.Product) error {
	result, err := r.pool.Exec(ctx, `
		UPDATE products SET name = $1, description = $2, price = $3,
		    image_urls = $4, tags = $5, status = $6, updated_at = $7
		WHERE id = $8 AND deleted_at IS NULL`,
		p.Name, p.Description, p.Price, p.ImageURLs, p.Tags, string(p.Status), time.Now().UTC(), p.ID,
	)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound("product")
	}
	return nil
}

func (r *ProductRepository) Delete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result, err := r.pool.Exec(ctx,
		`UPDATE products SET deleted_at = $1, updated_at = $1, status = $2 WHERE id = $3 AND deleted_at IS NULL`,
		now, string(entity.ProductStatusDeleted), id,
	)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound("product")
	}
	return nil
}

func (r *ProductRepository) List(ctx context.Context, filter repository.ProductFilter, page, perPage int) (*repository.ProductList, error) {
	offset := (page - 1) * perPage
	where := []string{"deleted_at IS NULL"}
	args := []interface{}{}
	idx := 1

	if filter.Status != "" {
		where = append(where, fmt.Sprintf("status = $%d", idx))
		args = append(args, string(filter.Status))
		idx++
	}
	if filter.CategoryID != nil {
		where = append(where, fmt.Sprintf("category_id = $%d", idx))
		args = append(args, *filter.CategoryID)
		idx++
	}
	if filter.SellerID != nil {
		where = append(where, fmt.Sprintf("seller_id = $%d", idx))
		args = append(args, *filter.SellerID)
		idx++
	}
	if filter.MinPrice != nil {
		where = append(where, fmt.Sprintf("price >= $%d", idx))
		args = append(args, *filter.MinPrice)
		idx++
	}
	if filter.MaxPrice != nil {
		where = append(where, fmt.Sprintf("price <= $%d", idx))
		args = append(args, *filter.MaxPrice)
		idx++
	}
	if filter.Search != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR description ILIKE $%d)", idx, idx))
		args = append(args, "%"+filter.Search+"%")
		idx++
	}

	whereSQL := "WHERE " + strings.Join(where, " AND ")

	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM products "+whereSQL, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count products: %w", err)
	}

	args = append(args, perPage, offset)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, seller_id, category_id, name, description, sku, price, currency,
		       stock, image_urls, tags, status, created_at, updated_at, deleted_at
		FROM products %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		whereSQL, idx, idx+1), args...)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []*entity.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return &repository.ProductList{
		Products:   products,
		Pagination: repository.Pagination{Page: page, PerPage: perPage, Total: total},
	}, nil
}

func (r *ProductRepository) UpdateStock(ctx context.Context, id uuid.UUID, delta int) error {
	result, err := r.pool.Exec(ctx,
		`UPDATE products SET stock = stock + $1, updated_at = $2 WHERE id = $3 AND deleted_at IS NULL`,
		delta, time.Now().UTC(), id,
	)
	if err != nil {
		return fmt.Errorf("update stock: %w", err)
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound("product")
	}
	return nil
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanProduct(s scanner) (*entity.Product, error) {
	var p entity.Product
	var status string
	var deletedAt *time.Time

	if err := s.Scan(
		&p.ID, &p.SellerID, &p.CategoryID,
		&p.Name, &p.Description, &p.SKU,
		&p.Price, &p.Currency, &p.Stock,
		&p.ImageURLs, &p.Tags,
		&status, &p.CreatedAt, &p.UpdatedAt, &deletedAt,
	); err != nil {
		return nil, err
	}

	p.Status = entity.ProductStatus(status)
	p.DeletedAt = deletedAt
	return &p, nil
}
