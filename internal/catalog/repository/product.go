package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/jackc/pgx/v5/pgconn"
)

type Product interface {
	Create(ctx context.Context, prod model.Product) error
	FindByID(ctx context.Context, id string) (model.Product, error)
}

type product struct {
	log *slog.Logger
	db  database.Provider
}

func NewProduct(log *slog.Logger, db database.Provider) Product {
	return &product{log: log, db: db}
}

func (r *product) Create(ctx context.Context, prod model.Product) error {
	const q = `INSERT INTO catalog.products
	(id, category_id, name, is_active, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6);`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q,
		prod.ID, prod.CategoryID, prod.Name, prod.IsActive, prod.CreatedAt, prod.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.ErrDuplicateProduct
		}
		return fmt.Errorf("create product: %w", err)
	}

	r.log.Info("Product created", "ID", prod.ID, "name", prod.Name)
	return nil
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
