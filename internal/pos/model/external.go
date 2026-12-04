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

type BranchStockInfo struct{
	BranchID uuid.UUID
	BranchIsActive bool
	AllowNegativeStock bool
	AvailableQuantity int
}

