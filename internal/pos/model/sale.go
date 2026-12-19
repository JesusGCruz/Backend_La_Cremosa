package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)
type SaleStatus string

const (
// SaleStatusInProgress: el cajero está armando la venta.
	SaleStatusInProgress SaleStatus = "in_progress"
)
// Sale es la venta en curso. Vive en memoria hasta que el pago se valide
// (CU-POS-002)
type Sale struct {
	ID        uuid.UUID
	CashierID uuid.UUID
	BranchID  uuid.UUID
	Status    SaleStatus
	StartedAt time.Time
	Items     []SaleItem
	Total     decimal.Decimal
}