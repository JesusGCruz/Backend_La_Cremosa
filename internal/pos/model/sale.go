package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)
type SaleStatus string
var (
	SaleStatusInProgress     SaleStatus = "IN_PROGRESS"
	SaleStatusPaymentPending SaleStatus = "PAYMENT_PENDING"
	SaleStatusCompleted      SaleStatus = "COMPLETED"
	SaleStatusCancelled      SaleStatus = "CANCELLED"
)

type SaleItem struct {
	ID           uuid.UUID
	SaleID       uuid.UUID
	VariantID    uuid.UUID
	NameSnapshot string
	UnitPrice    decimal.Decimal
	Quantity     int
	Subtotal     decimal.Decimal
}

type Sale struct {
	ID        uuid.UUID
	Folio     string
	BranchID  uuid.UUID
	CashierID uuid.UUID
	Status    SaleStatus
	Items     []SaleItem
	Total     decimal.Decimal
	CreatedAt time.Time
	UpdatedAt time.Time
}