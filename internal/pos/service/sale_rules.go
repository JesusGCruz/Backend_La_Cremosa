package service

import (
	"github.com/JesusGCruz/internal/pos/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

//la venta debe ser la que pide la petición, de la sucursal de la sesión y estar en curso.
func checkModifiable(s model.Sale, saleID, branchID uuid.UUID) error {
	if s.ID != saleID || s.BranchID != branchID || s.Status != model.SaleStatusInProgress {
		return ErrSaleNotModifiable
	}
	return nil
}
// findItem regresa la posición de la variante en la venta, o -1 si no está.
func findItem(items []model.SaleItem, variantID uuid.UUID) int {
	for i,it := range items {
		if it.VariantID == variantID{
		return i
		}
	}
	return -1
}
//calculatetotal suma los subtotales
//es el unico lugar que calcula el total, para que nunca se desincronice
func calculateTotal (items []model.SaleItem)decimal.Decimal  {
	total := decimal.Zero

	for _,i :=range items {
		total = total.Add(i.Subtotal)
	}
	return total
}

//realiza la comparacion de la cantidad que quedaria en la venta contra las existencias,Si no alcanzan y la sucursal no permite
//negativos, rechaza; si los permite deja pasar con un aviso

func checkStock(quantity int,stock Stock) (warning string, err error) {
	if  quantity <= stock.Available{
		return "",nil
	}
	if !stock.AllowsNegative {
		return "",ErrInsufficientStock
	}	
	return WarningNegativeStock,nil
}