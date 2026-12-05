package model

import (
	"time"

	"github.com/google/uuid"
)
type SaleStatus string

const (
// SaleStatusInProgress: el cajero está armando la venta.
	SaleStatusInProgress SaleStatus = "in_progress"
)
// Sale es la venta en curso. Vive en memoria hasta que el pago se valide
// (CU-POS-002). Todavía no tiene folio: nace al registrarse.
type Sale struct {
	ID        uuid.UUID
	CashierID uuid.UUID
	BranchID  uuid.UUID
	Status    SaleStatus
	StartedAt time.Time
}