package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JesusGCruz/internal/pos/model"
	"github.com/JesusGCruz/internal/pos/repository"
	"github.com/JesusGCruz/internal/pos/util"
	"github.com/google/uuid"
)

type Sale interface{
	Start(ctx context.Context, cashierID,branchID uuid.UUID)(model.Sale, error)
}
type sale struct{
	repo repository.Sale
}

var _ Sale = (*sale)(nil)

func NewSale(repo repository.Sale) Sale {
	return &sale{repo: repo}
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