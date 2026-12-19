package model

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type SaleItem struct {
	VariantID    uuid.UUID
	Name  string
	UnitPrice decimal.Decimal
	Quantity     int
	Subtotal   decimal.Decimal
}