package service

import (
	"context"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/repository"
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
	var out model.Category

	

	return out, nil
}
