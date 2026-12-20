// Posible renombrado por domain, ya que ahora contiene
// algo más que "modelos".
package model

import "errors"

var (
	ErrDuplicateCategory = errors.New("category already exists")
	ErrCategoryNotFound  = errors.New("category not found")

	// Product exceptions
	ErrProductNotFound = errors.New("product not found")

	// Variant exceptions
	ErrVariantNotFound = errors.New("variant not found")
)
