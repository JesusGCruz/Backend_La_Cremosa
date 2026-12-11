package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/JesusGCruz/internal/catalog/dto"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/gin-gonic/gin"
)

func handleError(c *gin.Context, err error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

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
	case errors.Is(err, service.ErrDuplicateCategory):
		res.Code = "ErrDuplicateCategory"
	case errors.Is(err, service.ErrInvalidBody):
		res.Code = "ErrInvalidBody"
	case errors.Is(err, service.ErrVariantNotFound):
		res.Code = "VariantNotFound"

	default:
		status = http.StatusInternalServerError
		res.Code = "UnexpectedError"
		res.Message = "Unexpected error in the central service"
		logger.Error("Server Error",
			slog.String("error", err.Error()),
			slog.String("path", c.FullPath()),
		)
	}

	c.JSON(status, res)
}
