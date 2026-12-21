// Posible renombrado por domain, ya que ahora contiene
// algo más que "modelos".
package model

import "errors"

var (
	ErrDuplicateCategory = errors.New("category already exists")
	ErrCategoryNotFound  = errors.New("category not found")
	
	// Product exceptions
	ErrDuplicateProduct = errors.New("product already exists")
	ErrProductNotFound = errors.New("product not found")
	
	// Variant exceptions
	ErrDuplicateVariant = errors.New("variant already exists")
	ErrVariantNotFound = errors.New("variant not found")
)
