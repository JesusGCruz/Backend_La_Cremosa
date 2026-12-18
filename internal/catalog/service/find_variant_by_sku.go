package service

import (
	"context"
	"database/sql"
	"errors"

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
	// truena si no encuentra nada
	variant, err := s.repoV.FindBySKU(ctx, sku)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.VariantDetails{}, ErrVariantNotFound
	}
	if err != nil {
		return dto.VariantDetails{}, err
	}

	// Recuperar información del producto asociado
	product, err := s.repoP.FindByID(ctx, variant.ProductID)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.VariantDetails{}, ErrProductNotFound
	}
	if err != nil {
		return dto.VariantDetails{}, err
	}
	
	// Recuperar información de la categoria asociada
	category, err := s.repoC.FindByID(ctx, product.CategoryID)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.VariantDetails{}, ErrCategoryNotFound
	}
	if err != nil {
		return dto.VariantDetails{}, err
	}

	// Construir la respuesta
	vDetails := dto.VariantDetailsFromModels(variant, product, category)

	return vDetails, nil
}
