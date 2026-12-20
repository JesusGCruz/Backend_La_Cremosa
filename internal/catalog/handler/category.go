package handler

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

type Category interface {
	CreateCategory(c *gin.Context)
}

type category struct {
	log              *slog.Logger
	createCategoryUC service.CreateCategoryUseCase
}

func NewCategory(log *slog.Logger, serv service.CreateCategoryUseCase) Category {
	return &category{
		log:              log,
		createCategoryUC: serv,
	}
}

func (h *category) CreateCategory(c *gin.Context) {
	var createCategory dto.CreateCategoryInput
	if err := c.ShouldBindBodyWithJSON(&createCategory); err != nil {
		handleError(c, h.log, fmt.Errorf("%w: %w", service.ErrInvalidBody, err))
		return
	}

	mCategory, err := h.createCategoryUC.Execute(c, createCategory.ToModel())
	if err != nil {
		handleError(c, h.log, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Category Created",
		"data":    dto.FromCategory(mCategory),
	})
}
