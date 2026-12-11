package handler

import (
	"net/http"

	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

type Variant interface {
	FindVariantBySKU(c *gin.Context)
}

type variant struct {
	findVariantBySKUUC service.FindVariantBySKUUseCase
}

func NewVariant(serv service.FindVariantBySKUUseCase) Variant {
	return &variant{findVariantBySKUUC: serv}
}

func (h *variant) FindVariantBySKU(c *gin.Context) {
	variant, err := h.findVariantBySKUUC.Execute(c, c.Param("sku"))
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, variant)
}
