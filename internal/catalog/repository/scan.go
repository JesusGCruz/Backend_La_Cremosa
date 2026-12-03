package repository

import (
	"fmt"

	"github.com/JesusGCruz/internal/catalog/model"
)

type scanner interface {
	Scan(dest ...any) error
}

func scanCategories(s scanner) (model.Category, error) {
	var (
		c   model.Category
		err error
	)
	err = s.Scan(
		&c.ID,
		&c.Name,
		&c.Is_active,
		&c.Created_at,
		&c.Created_by,
		&c.Updated_at,
		&c.Updated_by,
	)
	if err != nil {
		return model.Category{}, fmt.Errorf("scan categories: %w", err)
	}

	return c, nil
}
