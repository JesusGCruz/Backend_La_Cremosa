package wire

import (
	"github.com/JesusGCruz/internal/catalog/handler"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

func withCatalog(db database.Provider, router *gin.RouterGroup) {
	categoryRep := repository.NewCategory(db)
	productRep := repository.NewProduct(db)
	variantRep := repository.NewVariant(db)

	createCategoryS := service.NewCreateCategoryUseCase(categoryRep)
	findVariantBySKUS := service.NewFindVariantBySKUUseCase(categoryRep, productRep, variantRep)

	createCategoryH := handler.NewCategory(createCategoryS)
	productH := handler.NewVariant(findVariantBySKUS)

	router.POST("/categories", createCategoryH.CreateCategory)
	router.GET("/products/variants/:sku", productH.FindVariantBySKU)
}
