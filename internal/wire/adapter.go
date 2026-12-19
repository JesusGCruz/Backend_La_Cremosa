package wire

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusGCruz/internal/catalog"
	posSvc "github.com/JesusGCruz/internal/pos/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
)

type posCatalogAdapter struct {
	catalogAPI *catalog.CatalogAPI
}

var _ posSvc.Catalog = (*posCatalogAdapter)(nil)

func (a *posCatalogAdapter) FindVariant(ctx context.Context, codeVariant string) (posSvc.VariantInfo, error) {
	detailVariant, err := a.catalogAPI.FindVariantSnapshot(ctx, codeVariant)

	if err != nil {
		if errors.Is(err, catalog.ErrVariantNotFound) {
			return posSvc.VariantInfo{}, posSvc.ErrVariantNotFound
		}
		return posSvc.VariantInfo{}, err
	}

	id, err := uuid.Parse(detailVariant.Variant.ID)

	if err != nil {
		return posSvc.VariantInfo{}, fmt.Errorf("invalid variant id: %w", err)
	}
	//eliminar cuando se cambie de tipo any a tipo decimal
	price, err := toDecimal(detailVariant.Variant.Price)
	if err != nil {
		return posSvc.VariantInfo{}, err
	}
	//falta agregar el price =   Price: detailVariant.Variant.Price
	return posSvc.VariantInfo{ID: id,
		Attributes: detailVariant.DisplayName,
		//modificar
		Price: price,
		Active: detailVariant.Variant.IsActive &&
			detailVariant.Product.IsActive &&
			detailVariant.Category.IsActive}, nil

}

// quitar cuando cambies de tipo any a decimal
func toDecimal(v any) (decimal.Decimal, error) {
	switch n := v.(type) {
	case decimal.Decimal:
		return n, nil
	case pgtype.Numeric:
		if !n.Valid {
			return decimal.Zero, fmt.Errorf("null price")
		}
		return decimal.NewFromBigInt(n.Int, n.Exp), nil
	default:
		return decimal.Zero, fmt.Errorf("unsupported price type: %T", v)
	}
}
