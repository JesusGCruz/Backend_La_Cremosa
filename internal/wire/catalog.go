package wire

import (
	"log/slog"

	"github.com/JesusGCruz/internal/catalog"
	"github.com/JesusGCruz/internal/catalog/handler"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

func withCatalog(logger *slog.Logger, db database.Provider, router *gin.RouterGroup) catalog.API {
	categoryRep := repository.NewCategory(logger, db)
	productRep := repository.NewProduct(logger, db)
	variantRep := repository.NewVariant(logger, db)

	createCategoryUS := service.NewCreateCategoryUseCase(logger, categoryRep)
	findVariantBySKUUS := service.NewFindVariantBySKUUseCase(logger, categoryRep, productRep, variantRep)

	createCategoryH := handler.NewCategory(logger, createCategoryUS)
	variantH := handler.NewVariant(logger, findVariantBySKUUS)

	router.POST("/categories", createCategoryH.CreateCategory)
	router.GET("/products/variants/:sku", variantH.FindVariantBySKU)

	return catalog.NewAPI(catalog.APIDependencies{
		FindVariantBySKU: findVariantBySKUUS,
	})
}
