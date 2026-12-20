package wire

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusGCruz/internal/catalog"
	posSvc "github.com/JesusGCruz/internal/pos/service"
	"github.com/google/uuid"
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

	return posSvc.VariantInfo{ID: id,
		Attributes: detailVariant.DisplayName,
		Price:      detailVariant.Variant.Price,
		Active: detailVariant.Variant.IsActive &&
			detailVariant.Product.IsActive &&
			detailVariant.Category.IsActive,
	}, nil

}
