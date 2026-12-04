package wire

import (
	"github.com/JesusGCruz/internal/catalog/handler"
	"github.com/JesusGCruz/internal/catalog/repository"
	"github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

func withCatalog(db database.Provider, router *gin.Engine) {
	categoryRep := repository.NewCategory(db)
	createCategoryS := service.NewCreateCategoryUseCase(categoryRep)
	createCategoryH := handler.NewCategory(createCategoryS)

	routerCatalog := router.Group("/catalog")
	routerCatalog.GET("/products", createCategoryH.CreateCategory)
}
