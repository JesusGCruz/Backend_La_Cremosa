package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

type CreateCategoryInput struct {
	Name string `json:"name" binding:"required"`
}

func (r CreateCategoryInput) ToModel() model.Category {
	return model.Category{Name: r.Name}
}

type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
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
