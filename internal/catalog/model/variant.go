package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Variant struct {
	ID         string
	ProductID  string
	SKU        string
	Price      decimal.Decimal
	Attributes map[string]any
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
