package service

import "errors"

var (
	ErrInvalidNameLength         = errors.New("length of the category name is invalid")
	ErrEmptyName                 = errors.New("category name is empty")
	ErrContainsSpecialCharacters = errors.New("category name contains invalid characters")
	ErrMissingLetters            = errors.New("category name must contain two or more letters")
	ErrDuplicateCategory         = errors.New("category already exists")

	ErrInvalidBody = errors.New("category body is invalid")
)
