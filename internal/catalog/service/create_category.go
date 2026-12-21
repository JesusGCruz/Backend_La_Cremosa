package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

type CreateCategoryUseCase interface {
	Execute(ctx context.Context, category model.Category) (model.Category, error)
}

type createCategoryUseCase struct {
	log  *slog.Logger
	repo repository.Category
}

func NewCreateCategoryUseCase(log *slog.Logger, repo repository.Category) CreateCategoryUseCase {
	return &createCategoryUseCase{log: log, repo: repo}
}

func (s *createCategoryUseCase) Execute(ctx context.Context, category model.Category) (model.Category, error) {
	// #15: validar que no sean solo espacios
	category.Name = strings.TrimSpace(category.Name)
	if category.Name == "" {
		return model.Category{}, fmt.Errorf("category: %w", ErrEmptyName)
	}

	// #14: validar longitud minima de 2 y maxima de 35
	lenght := utf8.RuneCountInString(category.Name)
	if lenght < 2 || lenght > 35 {
		return model.Category{}, fmt.Errorf("category: %w", ErrInvalidNameLength)
	}

	// #16 y #18: validar que no contenga caracteres especiales
	re, err := regexp.Compile(`^[\p{Latin}0-9_&/-]+(?: [\p{Latin}0-9_&/-]+)*$`)
	if err != nil {
		return model.Category{}, fmt.Errorf("compile regular expression: %w", err)
	}
	if !re.Match([]byte(category.Name)) {
		return model.Category{}, fmt.Errorf("category: %w", ErrContainsSpecialCharacters)
	}

	// #17: validar que contenga al menos dos letras
	if !isTwoLetters(category.Name) {
		return model.Category{}, fmt.Errorf("category: %w", ErrMissingLetters)
	}

	// #19: validar que no exista otra categoria
	exists, err := s.repo.ExistsByName(ctx, category.Name)
	if err != nil {
		return model.Category{}, fmt.Errorf("validate category existence: %w", err)
	}
	if exists {
		return model.Category{}, model.ErrDuplicateCategory
	}

	// #20: asignar al registo el estado activo,
	// la fecha de creación y la fecha de la última modificación.
	now := time.Now().UTC()
	out := model.Category{
		ID:        util.NewID(),
		Name:      category.Name,
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// #21: enviar el registro hacia el repositorio de datos
	if err := s.repo.Create(ctx, out); err != nil {
		// #19: validar que no exista otra categoria
		if errors.Is(err, model.ErrDuplicateCategory) {
			return model.Category{}, fmt.Errorf("with name %s: %w", out.Name, err)
		}
		return model.Category{}, fmt.Errorf("execute create category: %w", err)
	}

	return out, nil
}

func isTwoLetters(text string) bool {
	letters := 0
	for _, letter := range text {
		if unicode.IsLetter(letter) {
			letters++
			if letters >= 2 {
				return true
			}
		}
	}
	return false
}
