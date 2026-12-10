package model_test

import (
	"testing"
	"time"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/google/uuid"
)

func TestSaleStruct(t *testing.T) {
	validCashier := uuid.New()
	validBranch := uuid.New()
	now := time.Now().UTC()

	sale := model.Sale{
		ID:        uuid.New(),
		CashierID: validCashier,
		BranchID:  validBranch,
		Status:    model.SaleStatusInProgress,
		StartedAt: now,
	}

	if sale.ID == uuid.Nil {
		t.Error("se esperaba un ID generado")
	}
	if sale.Status != model.SaleStatusInProgress {
		t.Errorf("estado esperado %q, se obtuvo %q", model.SaleStatusInProgress, sale.Status)
	}
	if sale.CashierID != validCashier || sale.BranchID != validBranch {
		t.Error("los IDs de cajero o sucursal no coinciden")
	}
}