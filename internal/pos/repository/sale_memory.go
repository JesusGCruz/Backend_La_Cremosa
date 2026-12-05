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