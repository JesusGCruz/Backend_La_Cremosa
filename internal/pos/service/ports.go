package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// VariantInfo es lo único que POS necesita saber de una variante.
type VariantInfo struct {
ID uuid.UUID
Attributes string
Price decimal.Decimal
Active bool
}

// Catalog es lo que POS le pide al módulo de Categoría.
type Catalog interface{
	// FindVariant busca una variante por el código que escaneó o escribió el
	// cajero. Si no existe, devuelve ErrVariantNotFound.
	FindVariant(ctx context.Context, codeVariant string)(VariantInfo,error)
}

// Stock son las existencias de una variante en una sucursal.
type Stock struct{ 
// Available puede ser 0 o negativo si la sucursal ya vendió sin existencias.	
Available int
// AllowsNegative indica si la sucursal permite vender sin existencias.
AllowsNegative bool
}
// Inventory es lo que POS le pide al módulo de Inventario.
type Inventory interface{
	StockFor(ctx context.Context, branchID, variantID uuid.UUID)(Stock,error)
}