package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/JesusGCruz/internal/pos/repository"
	"github.com/JesusGCruz/internal/pos/service"
)

// stubSaleRepo simula el comportamiento de repository.Sale para aislar la lógica de service.
type stubSaleRepo struct {
	createErr   error
	createCalls int
	savedSale   model.Sale
}

func (s *stubSaleRepo) Create(_ context.Context, sale model.Sale) error {
	s.createCalls++
	if s.createErr != nil {
		return s.createErr
	}
	s.savedSale = sale
	return nil
}

func TestSaleService_Start(t *testing.T) {
	ctx := context.Background()
	validCashier := uuid.New()
	validBranch := uuid.New()

	t.Run("inicia venta exitosamente con datos validos", func(t *testing.T) {
		repo := &stubSaleRepo{}
		svc := service.NewSale(repo)

		got, err := svc.Start(ctx, validCashier, validBranch)
		if err != nil {
			t.Fatalf("no se esperaba error, se obtuvo: %v", err)
		}
		if got.ID == uuid.Nil {
			t.Error("se esperaba un ID generado, se obtuvo uuid.Nil")
		}
		if got.CashierID != validCashier || got.BranchID != validBranch {
			t.Error("los IDs de cajero o sucursal no coinciden")
		}
		if got.Status != model.SaleStatusInProgress {
			t.Errorf("estado esperado %q, se obtuvo %q", model.SaleStatusInProgress, got.Status)
		}
		if repo.createCalls != 1 {
			t.Errorf("se esperaba 1 llamada a repo.Create, hubo %d", repo.createCalls)
		}
	})

	t.Run("falla con ErrInvalidSession si cashierID o branchID es nil", func(t *testing.T) {
		cases := []struct {
			name    string
			cashier uuid.UUID
			branch  uuid.UUID
		}{
			{"cashier nil", uuid.Nil, validBranch},
			{"branch nil", validCashier, uuid.Nil},
			{"ambos nil", uuid.Nil, uuid.Nil},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				repo := &stubSaleRepo{}
				svc := service.NewSale(repo)

				_, err := svc.Start(ctx, tc.cashier, tc.branch)
				if !errors.Is(err, service.ErrInvalidSession) {
					t.Errorf("error esperado %v, se obtuvo %v", service.ErrInvalidSession, err)
				}
				if repo.createCalls != 0 {
					t.Error("no deberia llamar al repositorio si la sesion es invalida")
				}
			})
		}
	})

	t.Run("traduce repository.ErrSaleExists a service.ErrSaleInProgress", func(t *testing.T) {
		repo := &stubSaleRepo{createErr: repository.ErrSaleExists}
		svc := service.NewSale(repo)

		_, err := svc.Start(ctx, validCashier, validBranch)
		if !errors.Is(err, service.ErrSaleInProgress) {
			t.Errorf("error esperado %v, se obtuvo %v", service.ErrSaleInProgress, err)
		}
	})

	t.Run("propaga errores inesperados del repositorio", func(t *testing.T) {
		dbErr := errors.New("connection reset")
		repo := &stubSaleRepo{createErr: dbErr}
		svc := service.NewSale(repo)

		_, err := svc.Start(ctx, validCashier, validBranch)
		if !errors.Is(err, dbErr) {
			t.Errorf("se esperaba que el error envolviera %v, se obtuvo %v", dbErr, err)
		}
	})
}