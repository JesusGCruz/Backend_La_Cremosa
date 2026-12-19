package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/JesusGCruz/internal/pos/dto"
	"github.com/JesusGCruz/internal/pos/model"
	"github.com/JesusGCruz/internal/pos/repository"
	"github.com/JesusGCruz/internal/pos/util"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)
type AddItemResult struct{
	Sale model.Sale
	Warning string
}
type Sale interface{
	Start(ctx context.Context, cashierID,branchID uuid.UUID)(model.Sale, error)

	AddItem(ctx context.Context, cashierID, branchID, saleID uuid.UUID, codeVariant string) (AddItemResult,error)

	LookupVariantByCode(ctx context.Context, branch_id uuid.UUID,codeVariant string)(dto.VariantLookupResponse, error)

	ChangeQuantity(ctx context.Context,cashierID, branchID,saleID,variantID uuid.UUID, quantity int)(AddItemResult,error)
	RemoveItem(ctx context.Context,cashierID,branchID,saleID,variantID uuid.UUID)(model.Sale,error)

	Cancel(ctx context.Context,cashierID,branchID,saleID uuid.UUID)error
}
//se agregan las interfaces de comunicacion a la estructura de la venta
type sale struct{
	repo repository.Sale
	catalog Catalog
	inventory Inventory
}

var _ Sale = (*sale)(nil)
// NewSale recibe interfaces, nunca structs concretos: en un test se le pasan
// fakes y el service corre sin ningún otro módulo.
func NewSale(repo repository.Sale,catalog Catalog,inventory Inventory) Sale {
	return &sale{repo: repo,catalog: catalog,inventory: inventory}
}

func (s *sale) Start(ctx context.Context, cashierID,branchID uuid.UUID)(model.Sale,error)  {
	if cashierID == uuid.Nil || branchID == uuid.Nil {
		return model.Sale{},ErrInvalidSession
	}

	newSale := model.Sale{
		ID: util.NewID(),
		CashierID: cashierID,
		BranchID: branchID,
		Status: model.SaleStatusInProgress,
		StartedAt: time.Now().UTC(),
	}

	if err:= s.repo.Create(ctx,newSale); err!=nil {
			if errors.Is(err, repository.ErrSaleExists) {
			return model.Sale{}, ErrSaleInProgress
		}
	return model.Sale{},fmt.Errorf("iniciar venta %w", err)
	}
	return newSale, nil
}

func (s *sale) AddItem(ctx context.Context, cashierID, branchID, saleID uuid.UUID, rawCode string) (AddItemResult, error) {
	if cashierID == uuid.Nil || branchID == uuid.Nil || saleID == uuid.Nil {
		return AddItemResult{}, ErrInvalidSession
	}

	// aquí se limpia y se descarta "solo espacios".
	code := strings.TrimSpace(rawCode)
	if code == "" {
		return AddItemResult{}, ErrEmptyVariantCode
	}

	// (revisión rápida): si la venta no sirve, no molestamos a nadie más.
	current, err := s.repo.Get(ctx, cashierID)
	if err != nil {
		return AddItemResult{}, mapSaleLookupError(err)
	}
	if err := checkModifiable(current, saleID, branchID); err != nil {
		return AddItemResult{}, err
	}

	// Pla variante y probable de fallar, por eso va antes que INV.
	variant, err := s.catalog.FindVariant(ctx, code)
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return AddItemResult{Sale: current}, ErrVariantNotFound
		}
		return AddItemResult{}, fmt.Errorf("consultar variante: %w", err)
	}
	if !variant.Active {
		return AddItemResult{Sale: current}, ErrVariantInactive
	}
	if !variant.Price.IsPositive() {
		return AddItemResult{Sale: current}, ErrInvalidPrice
	}

	// (consulta): las existencias se piden AQUÍ, fuera del bloqueo. La
	// comparación contra lo ya acumulado se hace dentro de Update.
	stock, err := s.inventory.StockFor(ctx, branchID, variant.ID)
	if err != nil {
		return AddItemResult{}, fmt.Errorf("consultar existencias: %w", err)
	}

	//(definitivo),  (regla) : todo lo que depende de la venta
	// actual va dentro del bloqueo.
	var warning string
	updated, err := s.repo.Update(ctx, cashierID, func(current *model.Sale) error {
		warning = "" // fn podría repetirse con otro repository; no arrastrar un aviso viejo

		if err := checkModifiable(*current, saleID, branchID); err != nil {
			return err
		}

		idx := findItem(current.Items, variant.ID)
		quantity := 1
		if idx >= 0 {
			quantity = current.Items[idx].Quantity + 1
		}

		war,err:=checkStock(quantity,stock)
		if err!=nil {
			return err
		}
		warning = war

		if idx >= 0 {
			// Ya estaba: se suma 1 y se conserva el precio con que se agregó.
			item := &current.Items[idx]
			item.Quantity = quantity
			item.Subtotal = item.UnitPrice.Mul(decimal.NewFromInt(int64(quantity)))
		} else {
			current.Items = append(current.Items, model.SaleItem{
				VariantID: variant.ID,
				Name:      variant.Attributes,
				UnitPrice: variant.Price,
				Quantity:  1,
				Subtotal:  variant.Price,
			})
		}

		current.Total = calculateTotal(current.Items)
		return nil
	})
	if err != nil {
		if errors.Is(err, repository.ErrSaleNotFound) {
			return AddItemResult{}, ErrSaleNotModifiable
		}
		if isBusinessError(err) {
			return AddItemResult{Sale: current}, err
		}
		return AddItemResult{}, fmt.Errorf("agregar variante: %w", err)
	}

	return AddItemResult{Sale: updated, Warning: warning}, nil
}

func (s *sale)LookupVariantByCode(ctx context.Context, branchID uuid.UUID,codeVariant string)(dto.VariantLookupResponse, error){
	if branchID== uuid.Nil{
		return dto.VariantLookupResponse{},ErrInvalidSession
	}

	code:= strings.TrimSpace(codeVariant)
	if code=="" {
		return dto.VariantLookupResponse{},ErrEmptyVariantCode
	}
	
	variant,err:= s.catalog.FindVariant(ctx, code)
	if err != nil {
		if errors.Is(err, ErrVariantNotFound) {
			return dto.VariantLookupResponse{}, ErrVariantNotFound
		}
		return dto.VariantLookupResponse{}, fmt.Errorf("consultar variante: %w", err)
	}


	stock,err :=s.inventory.StockFor(ctx,branchID,variant.ID)
	if err!=nil {
		return dto.VariantLookupResponse{},fmt.Errorf("getting stock for variant %s: %w", variant.ID, err)
	} 	

	return dto.VariantLookupResponse{VariantID: variant.ID,Name: variant.Attributes,UnitPrice: variant.Price,AvailableStock:stock.Available,Active: variant.Active},nil

}

func (s *sale)ChangeQuantity(ctx context.Context,cashierID, branchID,saleID,variantID uuid.UUID, quantity int)(AddItemResult,error) {
	if cashierID==uuid.Nil||branchID==uuid.Nil || saleID==uuid.Nil{
		return AddItemResult{},ErrInvalidSession
	}
	if quantity<=0 {
		return AddItemResult{},ErrInvalidQuantity		
	}

	currentSale,err:=s.repo.Get(ctx,cashierID) 
	
	if err!=nil {
		return AddItemResult{},mapSaleLookupError(err)
	}

	if err:=checkModifiable(currentSale,saleID,branchID);err!=nil {
		return AddItemResult{},err
	}
	if findItem(currentSale.Items,variantID)<0 {
		return AddItemResult{},ErrItemNotInSale
	}

	stock,err:=s.inventory.StockFor(ctx,branchID,variantID)
	if err!=nil {
		return AddItemResult{},fmt.Errorf("consultar existencias:%w", err)
	}
	var warning string
	var current model.Sale
	updated,err:=s.repo.Update(ctx,cashierID,func(s *model.Sale) error {
	warning=""
	current = *s

	if err:=checkModifiable(*s,saleID,branchID);err!=nil {
		return err
	}	

	idx:=findItem(s.Items,variantID)
	if idx<0 {
		return ErrItemNotInSale
	}

	war,err:=checkStock(quantity,stock)
	if err!=nil {
		return err
	}
	warning=war

	item:=&s.Items[idx]
	item.Quantity =quantity
	item.Subtotal =item.UnitPrice.Mul(decimal.NewFromInt(int64(quantity)))
	s.Total = calculateTotal(s.Items)
	return nil
	})
	if err!=nil {
		mapped := mapUpdatedError("cambiar cantidad",err)
		if isBusinessError(mapped) {
			return AddItemResult{Sale: current}, mapped
		}
		return AddItemResult{}, mapped
	}
	return AddItemResult{Sale: updated,Warning: warning},nil
}

func (s *sale)RemoveItem(ctx context.Context,cashierID,branchID,saleID,variantID uuid.UUID)(model.Sale,error)  {
	if cashierID==uuid.Nil||branchID==uuid.Nil||saleID==uuid.Nil {
		return model.Sale{},ErrInvalidSession
	}

	var current model.Sale
	update,err:=s.repo.Update(ctx,cashierID,func(s *model.Sale) error {
		current = *s
		if err:=checkModifiable(*s,saleID,branchID);err!=nil {
			return err
		}

		idx:=findItem(s.Items,variantID)
		if idx<0 {
			return ErrItemNotInSale
		}

		s.Items = slices.Delete(s.Items,idx,idx+1)
		s.Total =calculateTotal(s.Items)
		return nil
	})
	if err!=nil{
		if errors.Is(err,repository.ErrSaleNotFound) {
		return model.Sale{},ErrSaleNotModifiable		
		}
	
	if isBusinessError(err) {
		return current,err
	}
	return model.Sale{},fmt.Errorf("%w: %w",ErrRemoveFailed,err)
	}
	return update,nil
}

func (s *sale) Cancel(ctx context.Context,cashierID,branchID,saleId uuid.UUID)error{
	if cashierID==uuid.Nil ||branchID==uuid.Nil||saleId==uuid.Nil {
		return ErrInvalidSession
	}

	err:=s.repo.Delete(ctx,cashierID, func(s model.Sale) error {
		return checkModifiable(s,saleId,branchID)
	})
	if err!=nil {
		if errors.Is(err, repository.ErrSaleNotFound) {
			return ErrSaleNotModifiable
		}
		if isBusinessError(err) {
			return err
		}
		return fmt.Errorf("cancelar venta: %w",err)
	}
	return nil
}

func mapUpdatedError(op string,er error) error {
	if errors.Is(er,repository.ErrSaleNotFound) {
		return ErrSaleNotModifiable
	}
	if isBusinessError(er) {
		return	er
	}
	return fmt.Errorf("%s: %w",op,er)
}

// mapSaleLookupError traduce un fallo de lectura de la venta.
func mapSaleLookupError(err error) error {
	if errors.Is(err, repository.ErrSaleNotFound) {
		return ErrSaleNotModifiable
	}
	return fmt.Errorf("consultar venta: %w", err)
}

// isBusinessError dice si el error ya es uno del catálogo del service, para no
// envolverlo como si fuera un fallo inesperado.
func isBusinessError(err error) bool {
	return errors.Is(err, ErrSaleNotModifiable) || errors.Is(err, ErrInsufficientStock) ||
	errors.Is(err,ErrItemNotInSale)
}