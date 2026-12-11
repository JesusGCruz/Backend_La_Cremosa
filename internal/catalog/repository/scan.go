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
		&c.IsActive,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		return model.Category{}, fmt.Errorf("scan category: %w", err)
	}

	return c, nil
}

func scanProduct(s scanner) (model.Product, error) {
	var (
		p   model.Product
		err error
	)

	err = s.Scan(
		&p.ID,
		&p.CategoryID,
		&p.Name,
		&p.IsActive,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return model.Product{}, fmt.Errorf("scan product: %w", err)
	}

	return p, nil
}



func scanVariant(s scanner) (model.Variant, error) {
	var (
		v   model.Variant
		err error
	)

	err = s.Scan(
		&v.ID,
		&v.ProductID,
		&v.SKU,
		&v.Price,
		&v.Attributes,
		&v.IsActive,
		&v.CreatedAt,
		&v.UpdatedAt,
	)
	if err != nil {
		return model.Variant{}, fmt.Errorf("scan variant: %w", err)
	}

	return v, nil
}
