package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Variant interface {
	Create(ctx context.Context, vari model.Variant) error
	FindBySKU(ctx context.Context, sku string) (model.Variant, error)
}

type variant struct {
	log *slog.Logger
	db  database.Provider
}

var _ Variant = (*variant)(nil)

func NewVariant(log *slog.Logger, db database.Provider) Variant {
	return &variant{db: db}
}

func (r *variant) Create(ctx context.Context, vari model.Variant) error {
	const q = `INSERT INTO catalog.variants
	(id, product_id, sku, price, attributes, is_active, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8);`

	_, err := r.db.GetExecutor(ctx).Exec(ctx, q,
		vari.ID, vari.ProductID, vari.SKU, vari.Price, vari.Attributes,
		vari.IsActive, vari.IsActive, vari.CreatedAt, vari.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("%w: %w", model.ErrDuplicateVariant, err)
		}
		return fmt.Errorf("create variant: %w", err)
	}

	r.log.Info("Variant created", "ID", vari.ID, "SKU", vari.SKU)
	return nil
}

func (r *variant) FindBySKU(ctx context.Context, sku string) (model.Variant, error) {
	const q = `SELECT id, product_id, sku, price, attributes, is_active, created_at, updated_at 
	FROM catalog.variants
	WHERE UPPER(sku) = UPPER($1)`
	row := r.db.GetExecutor(ctx).QueryRow(ctx, q, sku)

	v, err := scanVariant(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Variant{}, model.ErrVariantNotFound
		}
		return model.Variant{}, fmt.Errorf("find variant with sku %s: %w", sku, err)
	}

	return v, nil
}
