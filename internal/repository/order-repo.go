package repository

import (
	"context"
	"database/sql"
	"my-go-app/internal/model"

	"github.com/google/uuid"
)

type OrderRepository struct {
	db *sql.DB
}

func NewOrderRepo(db *sql.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

// DB() exposes the underlying *sql.DB so the service layer can open transactions.
// In C# this is like exposing the DbContext or IDbConnection.
func (r *OrderRepository) DB() *sql.DB {
	return r.db
}

func (r *OrderRepository) Create(ctx context.Context, tx *sql.Tx, o *model.Order) error {
	return tx.QueryRowContext(ctx, `
		INSERT INTO orders (id, status, total)
		VALUES ($1, $2, $3)
		RETURNING id
	`, o.ID, o.Status, o.Total).Scan(&o.ID)
}

func (r *OrderRepository) CreateDetail(ctx context.Context, tx *sql.Tx, item *model.OrderItem) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO order_detail (order_id, menu_item_id, quantity, unit_price, subtotal)
		VALUES ($1, $2, $3, $4, $5)
	`, item.OrderID, item.MenuItemID, item.Quantity, item.UnitPrice, item.Subtotal)
	return err
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Order, error) {
	// Fetch the order header first
	row := r.db.QueryRowContext(ctx, `
		SELECT id, status, total FROM orders WHERE id = $1
	`, id)

	var o model.Order
	if err := row.Scan(&o.ID, &o.Status, &o.Total); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	// Then fetch the line items — same as loading a navigation property in EF Core
	rows, err := r.db.QueryContext(ctx, `
		SELECT order_id, menu_item_id, quantity, unit_price, subtotal
		FROM order_detail
		WHERE order_id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item model.OrderItem
		if err := rows.Scan(&item.OrderID, &item.MenuItemID, &item.Quantity, &item.UnitPrice, &item.Subtotal); err != nil {
			return nil, err
		}
		o.Items = append(o.Items, item)
	}

	return &o, nil
}

// UpdateQtyAndAvailabilityNoTx is used when no external transaction is needed.
// Separating the tx and no-tx variants keeps callers clean.
func (r *MenuRepository) UpdateQtyAndAvailabilityNoTx(ctx context.Context, id uuid.UUID, qty int) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE menu_items
		SET qty = $2,
		    is_available = CASE WHEN $2 > 0 THEN true ELSE false END,
		    updated_dt = NOW()
		WHERE id = $1
	`, id, qty)
	return err
}
