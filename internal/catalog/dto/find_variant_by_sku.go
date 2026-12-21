package dto

import (
	"github.com/JesusGCruz/internal/catalog/model"
)

type VariantDetails struct {
	Variant     Variant            `json:"variant"`
	Product     ProductForVariant  `json:"product"`
	Category    CategoryForVariant `json:"category"`
	DisplayName string             `json:"display_name"`
}

type ProductForVariant struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type CategoryForVariant struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

func VariantDetailsFromModels(v model.Variant, p model.Product, c model.Category, displayName string) VariantDetails {
	return VariantDetails{
		Variant: Variant{
			ID:         v.ID,
			SKU:        v.SKU,
			Price:      v.Price,
			Attributes: v.Attributes,
			IsActive:   v.IsActive,
			CreatedAt:  v.CreatedAt,
			UpdatedAt:  v.UpdatedAt,
		},
		Product: ProductForVariant{
			ID:       p.ID,
			Name:     p.Name,
			IsActive: p.IsActive,
		},
		Category: CategoryForVariant{
			ID:       c.ID,
			Name:     c.Name,
			IsActive: c.IsActive,
		},
		DisplayName: displayName,
	}
}
