package service

import "errors"

var (
	// Name exceptions
	ErrInvalidNameLength         = errors.New("length of the name is invalid")
	ErrEmptyName                 = errors.New("name is empty")
	ErrContainsSpecialCharacters = errors.New("name contains invalid characters")
	ErrMissingLetters            = errors.New("name must contain two or more letters")

	// Price exceptions
	ErrLessThanZero = errors.New("price is less than or equal to zero")

	// Attributes exceptions
	ErrEmptyattributes = errors.New("attributes are empty")
)
