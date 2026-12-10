package dto

import (
	"time"

	"github.com/JesusGCruz/internal/pos/model"
)

// ErrorResponse es la forma de todo error que sale por HTTP.
// El mensaje es para el cajero: nunca lleva datos técnicos.
type ErrorResponse struct {
	Error string `json:"error"`
}
type Sale struct{
	ID string 
	CashierID string
	BranchID string
	Status string
	StartedAt time.Time
}

// FromSale traduce la entidad del dominio a la forma que ve el cliente.
func FromSale(s model.Sale) Sale {
	return Sale{
		ID:        s.ID.String(),
		CashierID: s.CashierID.String(),
		BranchID:  s.BranchID.String(),
		Status:    string(s.Status),
		StartedAt: s.StartedAt,
	}
}

