package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type fakeSessionResolver struct{
	session Session
}

var _ SessionResolver = (*fakeSessionResolver)(nil)

func NewFakeSessionResolver(cashierID, branchID uuid.UUID) SessionResolver {
	return &fakeSessionResolver{session: Session{CashierID: cashierID, BranchID: branchID}}
}
func (f *fakeSessionResolver)Resolve(_ *gin.Context)(Session,error)  {
	return f.session,nil
}