package wire

import (
	"context"
	"errors"
	"fmt"

	catalogScv "github.com/JesusGCruz/internal/catalog/service"
	posSvc "github.com/JesusGCruz/internal/pos/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/shopspring/decimal"
)

type posCatalogadapter struct{	
	uc catalogScv.FindVariantBySKUUseCase
}

var _ posSvc.Catalog = (*posCatalogadapter)(nil)

func (a *posCatalogadapter) FindVariant(ctx context.Context,codeVariant string)(posSvc.VariantInfo,error) {
	detailvariant,err:=a.uc.Execute(ctx,codeVariant)

	if err!=nil {
		if errors.Is(err,catalogScv.ErrVariantNotFound) {
			return posSvc.VariantInfo{},posSvc.ErrVariantNotFound
		}
		return posSvc.VariantInfo{},err
	}

	id,err:= uuid.Parse(detailvariant.Variant.ID)

	if err !=nil {
		return posSvc.VariantInfo{},fmt.Errorf("invalid variant id: %w",err)
	}
	//eliminar cuando se cambie de tipo any a tipo decimal 
	price, err := toDecimal(detailvariant.Variant.Price)
	if err != nil {
		return posSvc.VariantInfo{}, err
	}
	//falta agregar el price =   Price: detailvariant.Variant.Price
	return posSvc.VariantInfo{ID: id,
		Attributes: detailvariant.DisplayName,
	//modificar
		Price: price,
		Active: detailvariant.Variant.IsActive&&
		detailvariant.Product.IsActive&&
		detailvariant.Category.IsActive},nil

}
//quitar cuando cambies de tipo any a decimal
func toDecimal(v any) (decimal.Decimal, error) {
	switch n := v.(type) {
	case decimal.Decimal:
		return n, nil
	case pgtype.Numeric:
		if !n.Valid {
			return decimal.Zero, fmt.Errorf("null price")
		}
		return decimal.NewFromBigInt(n.Int, n.Exp), nil
	default:
		return decimal.Zero, fmt.Errorf("unsupported price type: %T", v)
	}
}

