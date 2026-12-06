package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/util"
)

type CreateCategoryUseCase interface {
	Execute(ctx context.Context, category dto.CreateCategoryInput) (model.Category, error)
}

type createCategoryUseCase struct {
	repo repository.Category
}

func NewCreateCategoryUseCase(repo repository.Category) CreateCategoryUseCase {
	return &createCategoryUseCase{repo: repo}
}

func (s *createCategoryUseCase) Execute(ctx context.Context, category dto.CreateCategoryInput) (model.Category, error) {
	// #14: validar longitud minima de 2 y maxima de 35
	lenght := len(category.Name)
	if lenght < 2 || lenght > 35 {
		return model.Category{}, ErrInvalidNameLength
	}

	// #15: validar que no sean solo espacios
	category.Name = strings.TrimSpace(category.Name)
	lenght = len(category.Name)
	if lenght < 0 {
		return model.Category{}, ErrEmptyName
	}

	// #16 y #18: validar que no contenga caracteres especiales
	// preguntar si es correcto usar expresiones regulares
	// y en caso de que si, podria hacer todas las validaciones con una.
	re, err := regexp.Compile(`^[\p{Latin}0-9_&/-]+(?: [\p{Latin}0-9_&/-]+)*$`)
	if err != nil {
		return model.Category{}, fmt.Errorf("compile regular expression: %w", err)
	}
	if !re.Match([]byte(category.Name)) {
		return model.Category{}, ErrContainsSpecialCharacters
	}

	// #17: validar que contenga al menos dos letras
	if !isTwoLetters(category.Name) {
		return model.Category{}, ErrMissingLetters
	}

	// #19: validar que no exista otra categoria
	_, err = s.repo.FindByName(ctx, category.Name)
	if err == nil {
		return model.Category{}, ErrDuplicateCategory
	}

	// #20: asignar al registo el estado activo,
	// la fecha de creación y la fecha de la última modificación.
	now := time.Now().UTC()
	out := model.Category{
		ID:         util.NewID(),
		Name:       category.Name,
		Is_active:  true,
		Created_at: now,
		Updated_at: now,
	}

	// #21: enviar el registro hacia el repositorio de datos
	// if err := s.repo.Create(ctx, out); err != nil {
	// 	return model.Category{}, err
	// }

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
