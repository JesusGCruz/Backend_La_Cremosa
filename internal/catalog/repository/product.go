package repository

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
)

type Product interface {
	FindByID(ctx context.Context, id string) (model.Product, error)
}

type product struct {
	log *slog.Logger
	db  database.Provider
}

func NewProduct(log *slog.Logger, db database.Provider) Product {
	return &product{log: log, db: db}
}

func (r *product) FindByID(ctx context.Context, id string) (model.Product, error) {
	const q = `SELECT id, category_id, name, is_active, created_at, updated_at 
	FROM catalog.products
	WHERE id = $1`
	row := r.db.GetExecutor(ctx).QueryRow(ctx, q, id)

	p, err := scanProduct(row)
	if err != nil {
		return model.Product{}, fmt.Errorf("find product by id: %w", err)
	}

	return p, nil
}
