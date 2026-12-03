package handler

import (
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

type Category interface {
	CreateCategory(c *gin.Context)
}

type category struct {
	serv service.CreateCategoryUseCase
}

func NewCategory(serv service.CreateCategoryUseCase) Category {
	return &category{serv: serv}
}

func (h *category) CreateCategory(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Category Created",
	})
}
