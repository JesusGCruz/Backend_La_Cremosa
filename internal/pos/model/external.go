package model

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type VariantInfo struct{
	ID uuid.UUID
	Code string
	Name string
	UnitPrice decimal.Decimal
	IsActive bool  
}

type BranchInfo struct {
	ID                 uuid.UUID
	IsActive           bool
	AllowNegativeStock bool
}

type StockInfo struct {
	BranchID          uuid.UUID
	VariantID         uuid.UUID
	AvailableQuantity int
}