package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ecommerce/order-service/internal/domain/entity"
	"github.com/ecommerce/order-service/internal/domain/repository"
	"github.com/ecommerce/order-service/pkg/apperrors"
)

type orderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) repository.OrderRepository {
	return &orderRepository{pool: pool}
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return apperrors.ErrInternal(err)
	}
	defer tx.Rollback(ctx)

	addrJSON, err := json.Marshal(order.ShippingAddress)
	if err != nil {
		return apperrors.ErrInternal(err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO orders
		  (id, user_id, status, payment_status, subtotal, shipping_fee, discount_amount, total_amount, currency, shipping_address, notes, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		order.ID, order.UserID, order.Status, order.PaymentStatus,
		order.Subtotal, order.ShippingFee, order.DiscountAmount, order.TotalAmount, order.Currency,
		addrJSON, order.Notes, order.CreatedAt, order.UpdatedAt,
	)
	if err != nil {
		return apperrors.ErrInternal(err)
	}

	for _, item := range order.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (id, order_id, product_id, name, sku, price, quantity, subtotal)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			item.ID, order.ID, item.ProductID, item.Name, item.SKU,
			item.Price, item.Quantity, item.Subtotal,
		)
		if err != nil {
			return apperrors.ErrInternal(err)
		}
	}

	return tx.Commit(ctx)
}

func (r *orderRepository) FindByID(ctx context.Context, id uuid.UUID) (*entity.Order, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, user_id, status, payment_status, subtotal, shipping_fee, discount_amount, total_amount,
		       currency, shipping_address, notes, created_at, updated_at
		FROM orders WHERE id = $1`, id)

	order, err := scanOrder(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, apperrors.ErrNotFound("order", nil)
		}
		return nil, apperrors.ErrInternal(err)
	}

	items, err := r.fetchItems(ctx, id)
	if err != nil {
		return nil, err
	}
	order.Items = items
	return order, nil
}

func (r *orderRepository) FindByUserID(ctx context.Context, userID uuid.UUID, page, perPage int) (*repository.OrderList, error) {
	offset := (page - 1) * perPage

	var total int64
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM orders WHERE user_id=$1", userID).Scan(&total)

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, status, payment_status, subtotal, shipping_fee, discount_amount, total_amount,
		       currency, shipping_address, notes, created_at, updated_at
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, perPage, offset,
	)
	if err != nil {
		return nil, apperrors.ErrInternal(err)
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, apperrors.ErrInternal(err)
		}
		orders = append(orders, o)
	}
	return &repository.OrderList{
		Orders:     orders,
		Pagination: repository.Pagination{Page: page, PerPage: perPage, Total: total},
	}, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status entity.OrderStatus) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE orders SET status=$1, updated_at=$2 WHERE id=$3",
		status, time.Now().UTC(), id,
	)
	if err != nil {
		return apperrors.ErrInternal(err)
	}
	return nil
}

func (r *orderRepository) UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status entity.PaymentStatus) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE orders SET payment_status=$1, updated_at=$2 WHERE id=$3",
		status, time.Now().UTC(), id,
	)
	if err != nil {
		return apperrors.ErrInternal(err)
	}
	return nil
}

func (r *orderRepository) List(ctx context.Context, filter repository.OrderFilter, page, perPage int) (*repository.OrderList, error) {
	offset := (page - 1) * perPage

	var total int64
	r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM orders").Scan(&total)

	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, status, payment_status, subtotal, shipping_fee, discount_amount, total_amount,
		       currency, shipping_address, notes, created_at, updated_at
		FROM orders ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		perPage, offset,
	)
	if err != nil {
		return nil, apperrors.ErrInternal(err)
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, apperrors.ErrInternal(err)
		}
		orders = append(orders, o)
	}
	return &repository.OrderList{
		Orders:     orders,
		Pagination: repository.Pagination{Page: page, PerPage: perPage, Total: total},
	}, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanOrder(row scanner) (*entity.Order, error) {
	o := &entity.Order{}
	var addrJSON []byte
	err := row.Scan(
		&o.ID, &o.UserID, &o.Status, &o.PaymentStatus,
		&o.Subtotal, &o.ShippingFee, &o.DiscountAmount, &o.TotalAmount, &o.Currency,
		&addrJSON, &o.Notes, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(addrJSON, &o.ShippingAddress)
	return o, nil
}

func (r *orderRepository) fetchItems(ctx context.Context, orderID uuid.UUID) ([]entity.OrderItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, product_id, name, sku, price, quantity, subtotal
		FROM order_items WHERE order_id = $1`, orderID)
	if err != nil {
		return nil, apperrors.ErrInternal(err)
	}
	defer rows.Close()

	var items []entity.OrderItem
	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(&item.ID, &item.ProductID, &item.Name, &item.SKU, &item.Price, &item.Quantity, &item.Subtotal); err != nil {
			return nil, apperrors.ErrInternal(err)
		}
		items = append(items, item)
	}
	return items, nil
}
