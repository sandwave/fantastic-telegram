package repository

import (
	"context"
	"database/sql"
	"my-go-app/internal/model"

	"github.com/google/uuid"
)

type MenuRepository struct {
	db *sql.DB
}

func NewMenuRepo(db *sql.DB) *MenuRepository {
	return &MenuRepository{db: db}
}

func (r *MenuRepository) DB() *sql.DB {
	return r.db
}

func (r *MenuRepository) GetAll(ctx context.Context) ([]model.MenuItem, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, b.name AS category, a.name, a.description, a.price, a.qty, a.is_available
		FROM menu_items a
		INNER JOIN menu_categories b ON b.id = a.category_id
		ORDER BY b.display_cardinality, a.name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.MenuItem
	for rows.Next() {
		var i model.MenuItem
		// Scan order must match SELECT column order exactly — like DataReader.GetValue in C#
		if err := rows.Scan(&i.ID, &i.Category, &i.Name, &i.Description, &i.Price, &i.Qty, &i.Available); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, nil
}

func (r *MenuRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT a.id, b.name AS category, a.name, a.description, a.price, a.qty, a.is_available
		FROM menu_items a
		INNER JOIN menu_categories b ON b.id = a.category_id
		WHERE a.id = $1
	`, id)

	var i model.MenuItem
	err := row.Scan(&i.ID, &i.Category, &i.Name, &i.Description, &i.Price, &i.Qty, &i.Available)
	if err == sql.ErrNoRows {
		return nil, nil // caller checks for nil — Go's equivalent of returning null
	}
	return &i, err
}

// Takes *sql.Tx so this can participate in a transaction owned by the service layer.
// Think of it like passing a DbTransaction in C# ADO.NET.
func (r *MenuRepository) UpdateQtyAndAvailability(ctx context.Context, tx *sql.Tx, id uuid.UUID, qty int) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE menu_items
		SET qty = $2,
		    is_available = CASE WHEN $2 > 0 THEN true ELSE false END,
		    updated_dt = NOW()
		WHERE id = $1
	`, id, qty)
	return err
}
