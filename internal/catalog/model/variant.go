package model

import "time"

type Variant struct {
	ID         string
	ProductID  string
	SKU        string
	Price      any
	Attributes map[string]any
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
