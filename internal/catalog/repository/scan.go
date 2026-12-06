package repository

import (
	"fmt"

	"github.com/JesusGCruz/internal/catalog/model"
)

type scanner interface {
	Scan(dest ...any) error
}

func scanCategory(s scanner) (model.Category, error) {
	var (
		c   model.Category
		err error
	)
	err = s.Scan(
		&c.ID,
		&c.Name,
		&c.Is_active,
		&c.Created_at,
		&c.Updated_at,
	)
	if err != nil {
		return model.Category{}, fmt.Errorf("scan category: %w", err)
	}

	return c, nil
}
