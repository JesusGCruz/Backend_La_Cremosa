package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/JesusGCruz/internal/pos/repository"
)

func TestSaleMemory_Create(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewSaleMemory()

	cashierA := uuid.New()
	cashierB := uuid.New()
	branchID := uuid.New()

	saleA1 := model.Sale{
		ID:        uuid.New(),
		CashierID: cashierA,
		BranchID:  branchID,
		Status:    model.SaleStatusInProgress,
		StartedAt: time.Now(),
	}
	saleA2 := model.Sale{
		ID:        uuid.New(),
		CashierID: cashierA,
		BranchID:  branchID,
		Status:    model.SaleStatusInProgress,
		StartedAt: time.Now(),
	}
	saleB1 := model.Sale{
		ID:        uuid.New(),
		CashierID: cashierB,
		BranchID:  branchID,
		Status:    model.SaleStatusInProgress,
		StartedAt: time.Now(),
	}

t.Run("guarda venta nueva correctamente", func(t *testing.T) {
		if err := repo.Create(ctx, saleA1); err != nil {
			t.Fatalf("no se esperaba error al crear primera venta: %v", err)
		}
	})

	t.Run("rechaza segunda venta activa para el mismo cajero", func(t *testing.T) {
		err := repo.Create(ctx, saleA2)
		if err != repository.ErrSaleExists {
			t.Errorf("error esperado %v, se obtuvo %v", repository.ErrSaleExists, err)
		}
	})

	t.Run("permite venta simultanea de otro cajero", func(t *testing.T) {
		if err := repo.Create(ctx, saleB1); err != nil {
			t.Fatalf("no se esperaba error para cajero distinto: %v", err)
		}
	})
}