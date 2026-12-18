package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/JesusGCruz/internal/inventory/dto"
	"github.com/JesusGCruz/internal/inventory/model"
	"github.com/JesusGCruz/internal/inventory/service"
	"github.com/gin-gonic/gin"
)

// Branch expone un método por endpoint de sucursales
type Branch interface {
	Create(c *gin.Context)
}

// branch es la implementación privada del handler de sucursales
type branch struct {
	svc service.Branch
}

// Verificación en tiempo de compilación de que *branch cumple la interfaz Branch
var _ Branch = (*branch)(nil)

// NewBranch contruye el handler de sucursales recibiendo la interfaz service.Branch
func NewBranch(svc service.Branch) Branch {
	return &branch{svc: svc}

}

// Create atiende la petición HTTP para registrar una sucursal nueva
func (h *branch) Create(c *gin.Context) {
	var in dto.CreateBranch
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: "El cuerpo de la petición no es un JSON válido",
		})

		return
	}

	created, err := h.svc.Create(c.Request.Context(), in.ToModel())
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.SuccessResponse{
		Success: true,
		Message: "Sucursal guardada exitosamente",
		Data:    dto.FromBranch(created),
	})
}

// handleError traduce cualquier error tipado del dominio (model) a su código HTTP
// y escribe la respuesta en JSON estandar. Aqui se definen los códigos de error HTTP
func handleError(c *gin.Context, err error) {
	var valErr *model.ValidationError
	if errors.As(err, &valErr) {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Success: false,
			Message: valErr.Message,
			Field:   valErr.Field,
		})

		return

	}

	var internalErr *model.InternalError
	if errors.As(err, &internalErr) {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Success: false,
			Message: internalErr.Message,
		})

		return
	}

	//En caso de que llegue un error tipado, nunca se expone un err.Error() al cliente
	slog.ErrorContext(c.Request.Context(), "error no manejado en handler", "error", err)
	c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Success: false,
		Message: "Ocurrió un error interno inesperado. Intente nuevamente más tarde",
	})
}
