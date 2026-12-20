package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/jackc/pgx/v5"
)

type Variant interface {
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
