package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
)

type FindVariantBySKUUseCase interface {
	Execute(ctx context.Context, sku string) (FindVariantBySKUResult, error)
}

type FindVariantBySKUResult struct {
	Variant     model.Variant
	Product     model.Product
	Category    model.Category
	DisplayName string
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

func (s *findVariantBySKUUseCase) Execute(ctx context.Context, sku string) (FindVariantBySKUResult, error) {
	// validar el sku

	// Validar la existencia
	// truena si no encuentra nada
	variant, err := s.repoV.FindBySKU(ctx, sku)
	if errors.Is(err, sql.ErrNoRows) {
		return FindVariantBySKUResult{}, ErrVariantNotFound
	}
	if err != nil {
		return FindVariantBySKUResult{}, err
	}

	// Recuperar información del producto asociado
	product, err := s.repoP.FindByID(ctx, variant.ProductID)
	if errors.Is(err, sql.ErrNoRows) {
		return FindVariantBySKUResult{}, ErrProductNotFound
	}
	if err != nil {
		return FindVariantBySKUResult{}, err
	}

	// Recuperar información de la categoria asociada
	category, err := s.repoC.FindByID(ctx, product.CategoryID)
	if errors.Is(err, sql.ErrNoRows) {
		return FindVariantBySKUResult{}, ErrCategoryNotFound
	}
	if err != nil {
		return FindVariantBySKUResult{}, err
	}

	return FindVariantBySKUResult{
		Variant:     variant,
		Product:     product,
		Category:    category,
		DisplayName: composeDisplayName(variant, product, category),
	}, nil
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
