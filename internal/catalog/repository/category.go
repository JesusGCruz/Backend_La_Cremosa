package repository

import (
	"context"
	"fmt"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
)

type Category interface {
	List(ctx context.Context) ([]model.Category, error)
	FindByName(ctx context.Context, name string) (model.Category, error)
}

type category struct {
	db database.Provider
}

var _ Category = (*category)(nil)

func NewCategory(db database.Provider) Category {
	return &category{db: db}
}

func (r *category) List(ctx context.Context) ([]model.Category, error) {
	const q = `SELECT id, name, is_active, created_at, updated_at FROM catalog.categories`

	rows, err := r.db.GetExecutor(ctx).Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("execute query list: %w", err)
	}
	defer rows.Close()

	var out []model.Category
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, fmt.Errorf("read row of the list: %w", err)
		}

		out = append(out, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows of the list: %w", err)
	}

	return out, nil
}

func (r *category) FindByName(ctx context.Context, name string) (model.Category, error) {
	const q = `SELECT id, name, is_active, created_at, updated_at 
	FROM catalog.categories WHERE LOWER(name) = LOWER($1)`

	row := r.db.GetExecutor(ctx).QueryRow(ctx, q, name)
	out, err := scanCategory(row)
	if err != nil {
		return model.Category{}, fmt.Errorf("category not found: %w", err)
	}

	return out, nil
}
