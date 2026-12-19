package repository

import (
	"context"
	"sync"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/google/uuid"
)

type saleMemory struct {
	mu    sync.Mutex
	sales map[uuid.UUID]model.Sale
}

var _ Sale = (*saleMemory)(nil)

func NewSaleMemory() Sale {
	return &saleMemory{sales: make(map[uuid.UUID]model.Sale)}
}

func (r *saleMemory) Create(_ context.Context, s model.Sale) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.sales[s.CashierID]; exists {
		return ErrSaleExists
	}
	r.sales[s.CashierID] = s
	return nil
}

func (r *saleMemory) Update(_ context.Context, cashierID uuid.UUID, fn func(*model.Sale) error) (model.Sale, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	sale, exists := r.sales[cashierID]
	if !exists {
		return model.Sale{}, ErrSaleNotFound
	}
	work := clone(sale)
	if err := fn(&work); err != nil {
		return model.Sale{}, err
	}

	r.sales[cashierID] = clone(work)
	return clone(work), nil
}
func (r *saleMemory)Delete(_ context.Context,cashierID uuid.UUID, guard func(s model.Sale)error)error  {
	r.mu.Lock()
	defer r.mu.Unlock()

	stored,ok:=r.sales[cashierID]
	if !ok {
		return ErrSaleNotFound
	}
	if err:= guard(clone(stored));err!=nil {
		return err
	}

	delete(r.sales,cashierID)
	return nil
}
// clone copia la venta con su propio slice de líneas. Copiar la struct no basta:
// el slice comparte memoria con el original, y dos copias podrían pisarse.
func clone(s model.Sale) model.Sale{
	s.Items = append([]model.SaleItem(nil), s.Items...)
	return s
}

func (r *saleMemory) Get(_ context.Context, cashierID uuid.UUID) (model.Sale, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	stored, ok:= r.sales[cashierID]
	if !ok {
		return model.Sale{}, ErrSaleNotFound
	}
	return clone(stored), nil 
}