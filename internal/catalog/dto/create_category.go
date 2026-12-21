package dto

import (
	"github.com/JesusGCruz/internal/catalog/model"
)

type CreateCategoryInput struct {
	Name string `json:"name" binding:"required"`
}

func (r CreateCategoryInput) ToModel() model.Category {
	return model.Category{Name: r.Name}
}

func FromCategory(c model.Category) Category {
	return Category{
		ID:        c.ID,
		Name:      c.Name,
		IsActive:  c.IsActive,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}
