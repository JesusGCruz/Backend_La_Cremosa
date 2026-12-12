package model

import "time"

// Branch representa uan sucursal dentro del dominio del inventario.
// Contiene informacion relevante de la sucursal, como su nombre, direccion, contacto y estado de actividad.
type Branch struct {
	ID             string
	Name           string
	Neighborhood   string
	Street         string
	ExteriorNumber string
	InteriorNumber *string
	ZipCode        string
	State          string
	Municipality   string
	Locality       string
	PhoneNumber    string
	Email          string
	IsActive       bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
