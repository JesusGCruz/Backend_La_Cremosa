package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
	"github.com/shopspring/decimal"
)

type CreateProductCommand struct {
	CategoryID     string
	Name           string
	InitialVariant InitialVariantInput
}

type InitialVariantInput struct {
	SKU        string
	Price      decimal.Decimal
	Attributes map[string]any
}

type CreateProductResult struct {
	Product model.Product
	Variant model.Variant
}

type CreateProductUseCase interface {
	Execute(ctx context.Context, cmd CreateProductCommand) (CreateProductResult, error)
}

type createProductUC struct {
	log     *slog.Logger
	prodRep repository.Product
	variRep repository.Variant
}

func NewCreateProductUseCase(
	log *slog.Logger,
	prodRep repository.Product,
	variRep repository.Variant,
) CreateProductUseCase {
	return &createProductUC{
		log:     log,
		prodRep: prodRep,
		variRep: variRep,
	}
}

// Pendiente la implementación de transacciones
func (s *createProductUC) Execute(ctx context.Context, cmd CreateProductCommand) (CreateProductResult, error) {
	// validar y limpiar nombre del producto
	name, err := cleanProductName(cmd.Name)
	if err != nil {
		return CreateProductResult{}, err
	}

	// generar el registro del producto
	now := time.Now().UTC()
	prod := model.Product{
		ID:         util.NewID(),
		CategoryID: cmd.CategoryID,
		Name:       name,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	// guardar el registro del producto
	if err := s.prodRep.Create(ctx, prod); err != nil {
		if errors.Is(err, model.ErrDuplicateProduct) {
			return CreateProductResult{}, fmt.Errorf("%s product already exists: %w", prod.Name, err)
		}
		return CreateProductResult{}, fmt.Errorf("execute create product: %w", err)
	}

	// validaciones del precio
	if err := validatePrice(cmd.InitialVariant.Price); err != nil {
		// Aquí se cancela la transacción completa (rollback)
		return CreateProductResult{}, err
	}
	// validaciones de los atributos
	if err := validateAttributes(cmd.InitialVariant.Attributes); err != nil {
		// Aquí se cancela la transacción completa (rollback)
		return CreateProductResult{}, err
	}

	// generar el registro de la variante
	vari := model.Variant{
		ID:         util.NewID(),
		ProductID:  prod.ID,
		SKU:        cmd.InitialVariant.SKU,
		Price:      cmd.InitialVariant.Price,
		Attributes: cmd.InitialVariant.Attributes,
		IsActive:   true,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// guardar el registro de la variante
	if err := s.variRep.Create(ctx, vari); err != nil {
		// Aquí se cancela la transacción completa (rollback)
		if errors.Is(err, model.ErrDuplicateVariant) {
			return CreateProductResult{}, fmt.Errorf("%s variant already exists: %w", vari.SKU, err)
		}
		return CreateProductResult{}, fmt.Errorf("execute create variant: %w", err)
	}

	// completar transacción (commit)
	return CreateProductResult{
		Product: prod,
		Variant: vari,
	}, nil
}

func cleanProductName(name string) (string, error) {
	// validar que no sean solo espacios
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("product: %w", ErrEmptyName)
	}

	// validar longitud minima de 2 y maxima de 35
	lenght := utf8.RuneCountInString(name)
	if lenght < 2 || lenght > 35 {
		return "", fmt.Errorf("product: %w", ErrInvalidNameLength)
	}

	// validar que no contenga caracteres especiales
	re, err := regexp.Compile(`^[\p{Latin}0-9_&/-]+(?: [\p{Latin}0-9_&/-]+)*$`)
	if err != nil {
		return "", fmt.Errorf("compile regular expression: %w", err)
	}
	if !re.Match([]byte(name)) {
		return "", fmt.Errorf("product: %w", ErrContainsSpecialCharacters)
	}

	// validar que contenga al menos dos letras
	if !isTwoLetters(name) {
		return "", fmt.Errorf("product: %w", ErrMissingLetters)
	}
	return name, nil
}

func validatePrice(price decimal.Decimal) error {
	if price.LessThanOrEqual(decimal.Zero) {
		return ErrLessThanZero
	}
	return nil
}

func validateAttributes(attributes map[string]any) error {
	if len(attributes) <= 0 {
		return ErrEmptyattributes
	}
	return nil
}
