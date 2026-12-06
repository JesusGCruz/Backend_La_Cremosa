package handler

import (
	"errors"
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

func handleError(c *gin.Context, err error) {
	status := http.StatusBadRequest
	res := dto.CategoryError{
		Message: err.Error(),
	}

	switch {
	case errors.Is(err, service.ErrInvalidNameLength):
		res.Code = "ErrInvalidNameLength"
	case errors.Is(err, service.ErrEmptyName):
		res.Code = "ErrEmptyName"
	case errors.Is(err, service.ErrContainsSpecialCharacters):
		res.Code = "ErrContainsSpecialCharacters"
	case errors.Is(err, service.ErrMissingLetters):
		res.Code = "ErrMissingLetters"
	case errors.Is(err, service.ErrDuplicateCategory):
		res.Code = "ErrDuplicateCategory"
	case errors.Is(err, service.ErrInvalidBody):
		res.Code = "ErrInvalidBody"
	default:
		status = http.StatusInternalServerError
		res.Code = "UnexpectedError"
		res.Message = "Unexpected error in the central service"
	}

	c.JSON(status, res)
}
