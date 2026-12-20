package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/service"
)

// Exponer errores para su conversión
var (
	ErrVariantNotFound = model.ErrVariantNotFound
)

// Exponer solo lo que otros módulos pueden usar del Catálogo.
type API interface {
	FindVariantSnapshot(ctx context.Context, sku string) (VariantSnapshot, error)
}

// Dependencias necesarias para la API de Catalog
type APIDependencies struct {
	FindVariantBySKU service.FindVariantBySKUUseCase
}

type catalogAPI struct {
	findVariantBySKU service.FindVariantBySKUUseCase
}

var _ API = (*catalogAPI)(nil)

func NewAPI(deps APIDependencies) API {
	return &catalogAPI{
		findVariantBySKU: deps.FindVariantBySKU,
	}
}

func (api *catalogAPI) FindVariantSnapshot(ctx context.Context, sku string) (VariantSnapshot, error) {
	result, err := api.findVariantBySKU.Execute(ctx, sku)
	if err != nil {
		if errors.Is(err, model.ErrVariantNotFound) {
			return VariantSnapshot{}, ErrVariantNotFound
		}
		return VariantSnapshot{}, fmt.Errorf("catalog: find variant snapshot: %w", err)
	}

	details := dto.VariantDetailsFromModels(
		result.Variant,
		result.Product,
		result.Category,
		result.DisplayName,
	)
	return toSnapshot(details), nil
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
