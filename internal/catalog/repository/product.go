package repository

import (
	"context"
	"fmt"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
)

type Product interface {
	FindByID(ctx context.Context, id string) (model.Product, bool, error)
}

type product struct {
	db database.Provider
}

func NewProduct(db database.Provider) Product {
	return &product{db: db}
}

func (r *product) FindByID(ctx context.Context, id string) (model.Product, bool, error) {
	const q = `SELECT id, category_id, name, is_active, created_at, updated_at 
	FROM catalog.products
	WHERE id = $1`
	row := r.db.GetExecutor(ctx).QueryRow(ctx, q, id)

	p, err := scanProduct(row)
	if err != nil {
		return model.Product{}, false, fmt.Errorf("find product by id: %w", err)
	}

	return p, true, nil
}