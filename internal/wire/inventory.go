package wire

import (
	"github.com/JesusGCruz/internal/inventory/handler"
	"github.com/JesusGCruz/internal/inventory/repository"
	"github.com/JesusGCruz/internal/inventory/service"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

// withInventory ensambla las capas y registra sus rutas HTTP sobre el RouterGroup recibido
func withInventory(db database.Provider, router *gin.RouterGroup) {

	// Aqui se hace la inyección de dependencias de dentro hacia afuera
	branchRepo := repository.NewBranch(db)
	branchSvc := service.NewBranch(branchRepo)
	branchHandler := handler.NewBranch(branchSvc)

	//Registro de rutas del módulo bajo /inventory
	inventoryGroup := router.Group("/inventory")
	{

		branches := inventoryGroup.Group("/branches")
		{
			//Aqui se conectan los middlewares de auth?
			branches.POST("", branchHandler.Create)
		}
	}
}
