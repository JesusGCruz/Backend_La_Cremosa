package service

import "errors"

var (
	ErrInvalidName       = errors.New("category name is invalid")
	ErrDuplicateCategory = errors.New("category already exists")
)
