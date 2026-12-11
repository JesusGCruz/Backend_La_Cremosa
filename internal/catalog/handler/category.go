package handler

import (
	"fmt"
	"net/http"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

type Category interface {
	CreateCategory(c *gin.Context)
}

type category struct {
	createCategoryUC service.CreateCategoryUseCase
}

func NewCategory(serv service.CreateCategoryUseCase) Category {
	return &category{createCategoryUC: serv}
}

func (h *category) CreateCategory(c *gin.Context) {
	var createCategory dto.CreateCategoryInput
	if err := c.ShouldBindBodyWithJSON(&createCategory); err != nil {
		handleError(c, fmt.Errorf("%w: %w", service.ErrInvalidBody, err))
		return
	}

	mCategory, err := h.createCategoryUC.Execute(c, createCategory)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Category Created",
		"data":    dto.FromModel(mCategory),
	})
}