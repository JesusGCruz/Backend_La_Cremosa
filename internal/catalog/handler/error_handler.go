package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/model"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

var (
	// Request exceptions
	ErrInvalidBody = errors.New("category body is invalid")
)

func handleError(c *gin.Context, log *slog.Logger, err error) {
	status := http.StatusBadRequest
	res := dto.ErrorResponse{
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
	case errors.Is(err, model.ErrDuplicateCategory):
		status = http.StatusConflict
		res.Code = "ErrDuplicateCategory"
	case errors.Is(err, ErrInvalidBody):
		res.Code = "ErrInvalidBody"
	case errors.Is(err, model.ErrVariantNotFound):
		status = http.StatusNotFound
		res.Code = "VariantNotFound"

	default:
		status = http.StatusInternalServerError
		res.Code = "UnexpectedError"
		res.Message = "Unexpected error in the central service"
	}

	log.ErrorContext(c, "In Catalog",
		slog.String("error", err.Error()),
		slog.String("path", c.FullPath()),
	)

	c.JSON(status, res)
}
