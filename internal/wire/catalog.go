package wire

import (
	"log/slog"
	"os"

	"github.com/JesusGCruz/internal/catalog/handler"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

func withCatalog(db database.Provider, router *gin.RouterGroup) service.FindVariantBySKUUseCase{
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	categoryRep := repository.NewCategory(logger, db)
	productRep := repository.NewProduct(logger, db)
	variantRep := repository.NewVariant(logger, db)

	createCategoryS := service.NewCreateCategoryUseCase(logger, categoryRep)
	findVariantBySKUS := service.NewFindVariantBySKUUseCase(logger, categoryRep, productRep, variantRep)

	createCategoryH := handler.NewCategory(logger, createCategoryS)
	productH := handler.NewVariant(logger, findVariantBySKUS)

	router.POST("/categories", createCategoryH.CreateCategory)
	router.GET("/products/variants/:sku", productH.FindVariantBySKU)

	return findVariantBySKUS
}
