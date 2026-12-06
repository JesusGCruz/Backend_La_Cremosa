package dto

import (
	"time"

	"github.com/JesusGCruz/internal/catalog/model"
)

type CreateCategoryInput struct {
	Name string `json:"name" binding:"required"`
}

type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func FromModel(c model.Category) Category {
	return Category{
		ID:        c.ID,
		Name:      c.Name,
		IsActive:  c.IsActive,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
	}
}

type CategoryError struct {
	Code   string `json:"code"`
	// Field   string `json:"field"`
	Message string `json:"message"`
}
