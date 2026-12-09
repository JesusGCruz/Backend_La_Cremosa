package util

import "github.com/google/uuid"


// NewID genera un nuevo ID unico en formato UUID v7. Si ocurre un error al generar el UUID v7, se genera un UUID v4 como respaldo.
func NewID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}

	return id.String()
}