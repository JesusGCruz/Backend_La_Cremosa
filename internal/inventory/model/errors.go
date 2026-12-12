package model

import "fmt"

// ValidationError representa un error de validación de entrada de datos.
// Contiene información sobre el campo que causó el error y un mensaje descriptivo del error.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message

	}

	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// InternalError representa un error interno inesperado del sistema.
// Contiene un mensaje descriptivo del error.
type InternalError struct {
	Message string
}

func (e *InternalError) Error() string {
	return e.Message
}
