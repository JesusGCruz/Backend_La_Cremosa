package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
)

type FindVariantBySKUUseCase interface {
	Execute(ctx context.Context, sku string) (dto.VariantDetails, error)
}

type findVariantBySKUUseCase struct {
	log   *slog.Logger
	repoC repository.Category
	repoP repository.Product
	repoV repository.Variant
}

var _ FindVariantBySKUUseCase = (*findVariantBySKUUseCase)(nil)

func NewFindVariantBySKUUseCase(
	log *slog.Logger,
	repoC repository.Category,
	repoP repository.Product,
	repoV repository.Variant,
) FindVariantBySKUUseCase {
	return &findVariantBySKUUseCase{
		log:   log,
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
	vDetails.DisplayName = composeDisplayName(variant, product, category)

	return vDetails, nil
}

func composeDisplayName(v model.Variant, p model.Product, c model.Category) string {
	parts := []string{c.Name, p.Name}

	dnLenght := 0
	for key, value := range v.Attributes {
		parts = append(parts, key, fmt.Sprint(value))
		dnLenght++
		if dnLenght >= 2 {
			break
		}
	}

	return strings.Join(parts, " ")
}
