package wire

import (
	"context"

	"github.com/JesusGCruz/internal/pos/service"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	variantOK       = uuid.MustParse("00000000-0000-0000-0000-00000000a001")
	variantInactive = uuid.MustParse("00000000-0000-0000-0000-00000000a002")
	variantNoPrice  = uuid.MustParse("00000000-0000-0000-0000-00000000a003")
	variantNoStock  = uuid.MustParse("00000000-0000-0000-0000-00000000a004")
)

type fakeCatalog struct{
	varian map[string]service.VariantInfo
}

var _ service.Catalog = fakeCatalog{}

func newFakeCatalog() fakeCatalog {
	return fakeCatalog{varian: map[string]service.VariantInfo{
		"7501": {ID: variantOK, Attributes: "Playera negra M", Price: decimal.RequireFromString("150.50"), Active: true},
		"7502": {ID: variantInactive, Attributes: "Playera descontinuada", Price: decimal.RequireFromString("99.00"), Active: false},
		"7503": {ID: variantNoPrice, Attributes: "Playera sin precio", Price: decimal.Zero, Active: true},
		"7504": {ID: variantNoStock, Attributes: "Playera sin existencias", Price: decimal.RequireFromString("200.00"), Active: true},
	}}
}
func (f fakeCatalog) FindVariant(_ context.Context, code string) (service.VariantInfo, error) {
	v, ok := f.varian[code]
	if !ok {
		return service.VariantInfo{}, service.ErrVariantNotFound
	}
	return v, nil
}

type fakeInventory struct {
	stock map[uuid.UUID]service.Stock
}

var _ service.Inventory = fakeInventory{}

func newFakeInventory() fakeInventory {
	return fakeInventory{stock: map[uuid.UUID]service.Stock{
		variantOK:       {Available: 3, AllowsNegative: false},
		variantNoStock:  {Available: 0, AllowsNegative: true},
		variantInactive: {Available: 10},
		variantNoPrice:  {Available: 10},
	}}
}

func (f fakeInventory) StockFor(_ context.Context, _, variantID uuid.UUID) (service.Stock, error) {
	return f.stock[variantID], nil
}
