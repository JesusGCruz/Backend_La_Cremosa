package handler

import (
	"errors"
	"net/http"

	"github.com/JesusGCruz/internal/pos/dto"
	"github.com/JesusGCruz/internal/pos/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

const (
	// el identificador no cumple el formato (el 14.a sale del service).
	msgInvalidVariantFormat = "El identificador ingresado es inválido o no cumple con el formato establecido"
	// El id de venta de la ruta no es un uuid. El CU no define este caso.
	msgInvalidSaleID = "Venta no encontrada o identificador inválido"
	msgGeneric       = "Ocurrió un error. Intenta nuevamente."
	msgItemNotInSale = "Variante no encontrada en la venta"
)

type Sale interface {
	Start(c *gin.Context)
	AddItem(c *gin.Context)
	LookupVariantByCode(c *gin.Context)
	ChangeQuantity(c *gin.Context)
	RemoveItem(c *gin.Context)
	Cancel(c *gin.Context)
}

type sale struct {
	svc service.Sale
}

func NewSale(svc service.Sale) Sale {
	return &sale{svc: svc}
}
func (h *sale) Start(c *gin.Context) {
	sess, ok := SessionFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Sesión invalida"})
		return
	}
	created, err := h.svc.Start(c.Request.Context(), sess.CashierID, sess.BranchID)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.FromSale(created))
}

func (h *sale) AddItem(c *gin.Context) {
	sess, ok := SessionFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "sesión inválida"})
		return
	}

	saleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: msgInvalidSaleID})
		return
	}

	var in dto.AddItem
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: bindingMessage(err)})
		return
	}

	result, err := h.svc.AddItem(c.Request.Context(), sess.CashierID, sess.BranchID, saleID, in.VariantCode)
	if err != nil {
		if result.Sale.ID != uuid.Nil {
			if status, ok := businessErrorStatus(err); ok {
				c.JSON(status, dto.SaleErrorResponse{
					Sale:    dto.FromSale(result.Sale),
					Message: err.Error(),
				})
				return
			}
		}
		h.fail(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.FromAddItem(result.Sale, result.Warning))
}

func (h *sale) LookupVariantByCode(c *gin.Context) {
	sess, ok := SessionFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "sesión inválida"})
		return
	}

	var in dto.AddItem
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: bindingMessage(err)})
		return
	}

	result, err := h.svc.LookupVariantByCode(c.Request.Context(), sess.BranchID, in.VariantCode)
	if err != nil {
		h.fail(c, err)
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *sale) ChangeQuantity(c *gin.Context) {
	sess, ok := SessionFrom(c)

	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "sesión inválida"})
		return
	}

	saleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: msgInvalidSaleID})
		return
	}

	variantID, err := uuid.Parse(c.Param("variant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: msgItemNotInSale})
		return
	}

	var in dto.ChangeQuantity
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: service.ErrInvalidQuantity.Error()})
		return
	}
	result, err := h.svc.ChangeQuantity(c.Request.Context(), sess.CashierID, sess.BranchID, saleID, variantID, in.Quantity)
	if err != nil {
		h.fail(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.FromAddItem(result.Sale, result.Warning))
}

func (h *sale) RemoveItem(c *gin.Context) {
	sess, ok := SessionFrom(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "sesión invalida"})
		return
	}

	saleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: msgInvalidSaleID})
		return
	}

	variantID, err := uuid.Parse(c.Param("variant_id"))
	if err != nil {
		c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: msgItemNotInSale})
		return
	}

	updated, err := h.svc.RemoveItem(c.Request.Context(), sess.CashierID, sess.BranchID, saleID, variantID)
	if err != nil {
		h.fail(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.FromSale(updated))
}

func (h *sale) Cancel(c *gin.Context) {
	sess, ok := SessionFrom(c)

	if !ok {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "sesión invalida"})
		return
	}

	saleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: msgInvalidSaleID})
		return
	}
	if err := h.svc.Cancel(c.Request.Context(), sess.CashierID, sess.BranchID, saleID); err != nil {
		h.fail(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": saleID, "status": "cancelled"})
}

// bindingMessage convierte el error técnico del validador en el mensaje del CU.
// Nunca se devuelve el texto crudo del validador: el CU prohíbe datos técnicos.
func bindingMessage(err error) string {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		for _, fe := range verrs {
			if fe.Tag() == "required" {
				return service.ErrEmptyVariantCode.Error() // 14.a
			}
		}
	}
	return msgInvalidVariantFormat // 14.b, y también JSON mal formado
}

func businessErrorStatus(err error) (int, bool) {
	switch {
	case errors.Is(err, service.ErrInvalidSession):
		return http.StatusUnauthorized, true
	case errors.Is(err, service.ErrEmptyVariantCode):
		return http.StatusBadRequest, true
	case errors.Is(err, service.ErrVariantNotFound):
		return http.StatusNotFound, true
	case errors.Is(err, service.ErrVariantInactive), errors.Is(err, service.ErrInvalidPrice):
		return http.StatusUnprocessableEntity, true
	case errors.Is(err, service.ErrSaleInProgress),
		errors.Is(err, service.ErrSaleNotModifiable),
		errors.Is(err, service.ErrInsufficientStock):
		return http.StatusConflict, true
	case errors.Is(err, service.ErrInvalidQuantity):
		return http.StatusBadRequest, true
	case errors.Is(err, service.ErrItemNotInSale):
		return http.StatusNotFound, true
	default:
		return 0, false
	}
}

// fail traduce errores del service a HTTP. Los de negocio tienen mensaje seguro
// para el cajero; cualquier otro se registra y se responde genérico.
func (h *sale) fail(c *gin.Context, err error) {
	status, ok := businessErrorStatus(err)
	if !ok {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: msgGeneric})
		return
	}

	c.JSON(status, dto.ErrorResponse{Error: err.Error()})
}
