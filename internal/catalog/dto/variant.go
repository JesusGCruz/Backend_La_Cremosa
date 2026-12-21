package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

type Variant struct {
	ID         string          `json:"id"`
	SKU        string          `json:"sku"`
	Price      decimal.Decimal `json:"price"`
	Attributes map[string]any  `json:"attributes"`
	IsActive   bool            `json:"is_active"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}
