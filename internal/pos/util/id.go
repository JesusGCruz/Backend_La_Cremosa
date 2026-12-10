package util

import "github.com/google/uuid"

func NewID() uuid.UUID  {
	id,error := uuid.NewV7()
	if error!=nil {
		return uuid.New()
	}
	return id
}