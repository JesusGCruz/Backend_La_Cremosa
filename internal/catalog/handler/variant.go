package handler

import (
	"log/slog"
	"net/http"

	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

type Variant interface {
	FindVariantBySKU(c *gin.Context)
}

type variant struct {
	log                *slog.Logger
	findVariantBySKUUC service.FindVariantBySKUUseCase
}

func NewVariant(log *slog.Logger, serv service.FindVariantBySKUUseCase) Variant {
	return &variant{log: log, findVariantBySKUUC: serv}
}

func (h *variant) FindVariantBySKU(c *gin.Context) {
	variant, err := h.findVariantBySKUUC.Execute(c, c.Param("sku"))
	if err != nil {
		handleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusOK, variant)
}
