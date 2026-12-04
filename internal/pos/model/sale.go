package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)
type SaleStatus string
const (
	SaleStatusInProgress     SaleStatus = "IN_PROGRESS"
	SaleStatusPaymentPending SaleStatus = "PAYMENT_PENDING"
	SaleStatusCompleted      SaleStatus = "COMPLETED"
	SaleStatusCancelled      SaleStatus = "CANCELLED"
)

type SaleItem struct {
	VariantID    uuid.UUID
	NameSnapshot string
	UnitPrice    decimal.Decimal // precio congelado al agregar
	Quantity     int             // entero > 0
}

type Sale struct {
	BranchID  uuid.UUID
	CashierID uuid.UUID
	Status    SaleStatus
	Items     []SaleItem
	Total     decimal.Decimal
	StartedAt time.Time
	Folio int64
}