package service

import "errors"

var (
	// Request exceptions
	ErrInvalidBody = errors.New("category body is invalid")

	// Category exceptions
	ErrInvalidNameLength         = errors.New("length of the category name is invalid")
	ErrEmptyName                 = errors.New("category name is empty")
	ErrContainsSpecialCharacters = errors.New("category name contains invalid characters")
	ErrMissingLetters            = errors.New("category name must contain two or more letters")
	ErrDuplicateCategory         = errors.New("category already exists")
	ErrCategoryNotFound          = errors.New("category not found")

	// Product exceptions
	ErrProductNotFound = errors.New("product not found")

	// Variant exceptions
	ErrVariantNotFound = errors.New("variant not found")
)
