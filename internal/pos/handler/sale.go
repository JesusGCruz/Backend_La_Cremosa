package handler

import (
	"errors"
	"net/http"

	"github.com/JesusGCruz/internal/pos/dto"
	"github.com/JesusGCruz/internal/pos/service"
	"github.com/gin-gonic/gin"
)

type Sale interface {
	Start (c *gin.Context )
}

type sale struct{
	svc service.Sale
}

func NewSale(svc service.Sale) Sale {
	return &sale{svc: svc}
}
func (h *sale) Start(c *gin.Context) {
	sess,ok:=SessionFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized,dto.ErrorResponse{Error: "Sesión invalida"})
		return 	
	}
	created,err:=h.svc.Start(c.Request.Context(),sess.CashierID,sess.BranchID)
	if err!=nil {
		h.fail(c,err)
		return
	}
	c.JSON(http.StatusCreated, dto.FromSale(created))
}

func (h *sale)fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidSession):
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: err.Error()})
	case errors.Is(err, service.ErrSaleInProgress):
		c.JSON(http.StatusConflict, dto.ErrorResponse{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Ocurrió un error. Intenta nuevamente."})
	}
}