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

// NotFoundError representa un recurso que no existe en el sistema
// Contiene un mensaje descriptivo del error.
type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

// InactiveResourceError representa un recurso que existe pero esta en estado inactivo
// Contiene un mensaje descriptivo del error.
type InactiveResourceError struct {
	Message string
}

func (e *InactiveResourceError) Error() string {
	return e.Message
}

// BusinessRuleError representa el incumplimiento de una regla de negocio en el sistema.
// Contiene un mensaje descriptivo del error.
type BusinessRuleError struct {
	Message string
}

func (e *BusinessRuleError) Error() string {
	return e.Message
}

// ConflictError representa un error de conflicto de unicidad de un recurso en el sistema.
// Contiene un mensaje descriptivo del error.
type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	return e.Message
}

// ForbiddenError representa un error de una denegación de acceso dependiente de los datos del negocio.
// Contiene un mensaje descriptivo del error.
type ForbiddenError struct {
	Message string
}

func (e *ForbiddenError) Error() string {
	return e.Message
}

// InternalError representa un error interno inesperado del sistema.
// Contiene un mensaje descriptivo del error.
type InternalError struct {
	Message string
}

func (e *InternalError) Error() string {
	return e.Message
}
