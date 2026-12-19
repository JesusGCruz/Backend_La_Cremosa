package dto

import (
	"time"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// ErrorResponse es la forma de todo error que sale por HTTP.
// El mensaje es para el cajero: nunca lleva datos técnicos.
type ErrorResponse struct {
	Error string `json:"error"`
}
type SaleErrorResponse struct {
	Sale    Sale   `json:"sale"`
	Message string `json:"message"`
}
type Sale struct {
	ID        string     `json:"id"`
	CashierID string     `json:"cashier_id"`
	BranchID  string     `json:"branch_id"`
	Status    string     `json:"status"`
	StartedAt time.Time  `json:"started_at"`
	Items     []SaleItem `json:"items"`
	Total     string     `json:"total"`
}

// Solo trae el identificador que escaneó o escribió el cajero. El id de la venta
// viaja en la ruta, y el cajero y la sucursal salen de la sesión, nunca del body.
type AddItem struct {
	VariantCode string `json:"variant_code" binding:"required,max=64"`
}

// SaleItem es una línea de la venta tal como la ve la pantalla.
type SaleItem struct {
	VariantID string `json:"variant_id"`
	Name      string `json:"name"`
	Quantity  int    `json:"quantity"`
	UnitPrice string `json:"unit_price"`
	Subtotal     string `json:"subtotal"`
}
// AddItemResult es la respuesta de agregar una variante: la venta actualizada y,
// solo cuando aplica, un aviso para el cajero.
type AddItemResult struct {
	Sale Sale `json:"sale"`
	Warning string `json:"warning,omitempty"`
}
type VariantLookupResponse struct{
	VariantID      uuid.UUID `json:"variant_id"`
    Name           string    `json:"name"`
    UnitPrice      decimal.Decimal   `json:"unit_price"` // o decimal.Decimal según uses
    AvailableStock int       `json:"available_stock"`
	Active 		bool `json:"active"`
}

//ChangeQuantity es el body de PATCH /api/v1/pos/sales/{id}/items/{variant_id}
type ChangeQuantity struct{
	Quantity int `json:"quantity" binding:"required,gt=0"`
}
// FromSale traduce la entidad del dominio a la forma que ve el cliente.
func FromSale(s model.Sale) Sale {
	// make con len 0 y no var: un slice nil se serializa como null, y la pantalla
	// necesita [] cuando la venta aún no tiene líneas.
	items := make([]SaleItem, 0, len(s.Items))
	for _, it := range s.Items {
		items = append(items, SaleItem{
			VariantID: it.VariantID.String(),
			Name:      it.Name,
			UnitPrice: it.UnitPrice.StringFixed(2),
			Quantity:  it.Quantity,
			Subtotal:  it.Subtotal.StringFixed(2),
		})
	}

	return Sale{
		ID:        s.ID.String(),
		CashierID: s.CashierID.String(),
		BranchID:  s.BranchID.String(),
		Status:    string(s.Status),
		StartedAt: s.StartedAt,
		Items:     items,
		Total:     s.Total.StringFixed(2),
	}
}

// FromAddItem arma la respuesta de agregar variante.
func FromAddItem(s model.Sale, warning string) AddItemResult {
	return AddItemResult{Sale: FromSale(s), Warning: warning}
}
