package model

import (
	"context"
	"uuid"
)
type CatalogProvider interface {
	GetVariantByCode(ctx context.Context, code string)(*VariantInfo, error)
}

type BranchProvider interface{
	IsBranchActive(ctx context.Context, branchID uuid.UUID)(bool, error)
	GetStockInfo(ctx context.Context, branchID uuid.UUID, variantID uuid.UUID)(*BranchStockInfo, error)
}