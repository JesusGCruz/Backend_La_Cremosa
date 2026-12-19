package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
)

// Exponer errores para su conversión
var (
	ErrCategoryNotFound = service.ErrCategoryNotFound
	ErrProductNotFound  = service.ErrProductNotFound
	ErrVariantNotFound  = service.ErrVariantNotFound
)

// Exponer solo lo que otros módulos pueden usar del Catálogo.
type CatalogAPI struct {
	FindVariantBySKU service.FindVariantBySKUUseCase
	// Se agrega lo que pida
}

func (api *CatalogAPI) FindVariantSnapshot(ctx context.Context, sku string) (VariantSnapshot, error) {
	vd, err := api.FindVariantBySKU.Execute(ctx, sku)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrVariantNotFound):
			return VariantSnapshot{}, ErrVariantNotFound

		case errors.Is(err, service.ErrProductNotFound):
			return VariantSnapshot{}, ErrProductNotFound

		case errors.Is(err, service.ErrCategoryNotFound):
			return VariantSnapshot{}, ErrCategoryNotFound

		default:
			return VariantSnapshot{}, fmt.Errorf("catalog: find variant snapshot: %w", err)
		}
	}

	return toSnapshot(vd), nil
}

type VariantSnapshot struct {
	Variant     dto.Variant            `json:"variant"`
	Product     dto.ProductForVariant  `json:"product"`
	Category    dto.CategoryForVariant `json:"category"`
	DisplayName string                 `json:"display_name"`
}

func toSnapshot(vd dto.VariantDetails) VariantSnapshot {
	return VariantSnapshot{
		Variant:     vd.Variant,
		Product:     vd.Product,
		Category:    vd.Category,
		DisplayName: vd.DisplayName,
	}
}
