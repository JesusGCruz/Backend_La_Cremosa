package dto

import (
	"time"

	"github.com/JesusGCruz/internal/inventory/model"
)

// CreateBranch representa el cuerpo del JSON recibido para registrar una sucursal
type CreateBranch struct {
	Name           string  `json:"name"`
	Neighborhood   string  `json:"neighborhood"`
	Street         string  `json:"street"`
	ExteriorNumber string  `json:"exterior_number"`
	InteriorNumber *string `json:"interior_number"`
	ZipCode        string  `json:"zip_code"`
	State          string  `json:"state"`
	Municipality   string  `json:"municipality"`
	Locality       string  `json:"locality"`
	PhoneNumber    string  `json:"phone_number"`
	Email          string  `json:"email"`
}

// ToModel convierte el payload HTTP en una entidad de dominio unicamente con los 11 campos que el actor puede capturar
func (c CreateBranch) ToModel() model.Branch {
	return model.Branch{
		Name:           c.Name,
		Neighborhood:   c.Neighborhood,
		Street:         c.Street,
		ExteriorNumber: c.ExteriorNumber,
		InteriorNumber: c.InteriorNumber,
		ZipCode:        c.ZipCode,
		State:          c.State,
		Municipality:   c.Municipality,
		Locality:       c.Locality,
		PhoneNumber:    c.PhoneNumber,
		Email:          c.Email,
	}
}

// Branch representa la respuesta JSON de una sucursal registrada
type Branch struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Neighborhood   string    `json:"neighborhood"`
	Street         string    `json:"street"`
	ExteriorNumber string    `json:"exterior_number"`
	InteriorNumber *string   `json:"interior_number"`
	ZipCode        string    `json:"zip_code"`
	State          string    `json:"state"`
	Municipality   string    `json:"municipality"`
	Locality       string    `json:"locality"`
	PhoneNumber    string    `json:"phone_number"`
	Email          string    `json:"email"`
	Status         bool      `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// FromBranch convierte una entidad model.Branch en su representación JSON de respuesta
func FromBranch(b model.Branch) Branch {
	return Branch{
		ID:             b.ID,
		Name:           b.Name,
		Neighborhood:   b.Neighborhood,
		Street:         b.Street,
		ExteriorNumber: b.ExteriorNumber,
		InteriorNumber: b.InteriorNumber,
		ZipCode:        b.ZipCode,
		State:          b.State,
		Municipality:   b.Municipality,
		Locality:       b.Locality,
		PhoneNumber:    b.PhoneNumber,
		Email:          b.Email,
		Status:         b.IsActive,
		CreatedAt:      b.CreatedAt,
		UpdatedAt:      b.UpdatedAt,
	}
}

// SuccessResponse define la estructura JSON para las respuestas exitosas
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// SuccessResponse define la estructura JSON para las respuestas de error
type ErrorResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}
