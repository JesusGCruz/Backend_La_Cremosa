package service

import (
	"context"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/repository"
)

type FindVariantBySKUUseCase interface {
	Execute(ctx context.Context, sku string) (dto.VariantDetails, error)
}

type findVariantBySKUUseCase struct {
	repoC repository.Category
	repoP repository.Product
	repoV repository.Variant
}

var _ FindVariantBySKUUseCase = (*findVariantBySKUUseCase)(nil)

func NewFindVariantBySKUUseCase(
	repoC repository.Category,
	repoP repository.Product,
	repoV repository.Variant,
) FindVariantBySKUUseCase {
	return &findVariantBySKUUseCase{
		repoC: repoC,
		repoP: repoP,
		repoV: repoV,
	}
}

func (s *findVariantBySKUUseCase) Execute(ctx context.Context, sku string) (dto.VariantDetails, error) {
	// validar el sku
	
	// Validar la existencia
	variant, exists, err := s.repoV.FindBySKU(ctx, sku)
	if err != nil {
		return dto.VariantDetails{}, err
	}
	if !exists {
		return dto.VariantDetails{}, ErrVariantNotFound
	}

	// Recuperar información del producto asociado
	product, exists, err := s.repoP.FindByID(ctx, variant.ProductID)
	if err != nil {
		return dto.VariantDetails{}, err
	}
	
	// Recuperar información de la categoria asociada
	category, err := s.repoC.FindByID(ctx, product.CategoryID)
	if err != nil {
		return dto.VariantDetails{}, err
	}

	// Construir la respuesta
	vDetails := dto.VariantDetailsFromModels(variant, product, category)

	return vDetails, nil
}
