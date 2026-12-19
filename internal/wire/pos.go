package wire

import (
	"context"

	catalogSvc "github.com/JesusGCruz/internal/catalog/service"
	"github.com/JesusGCruz/internal/pos/handler"
	"github.com/JesusGCruz/internal/pos/repository"
	"github.com/JesusGCruz/internal/pos/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// TEMPORAL: cajero y sucursal fijos mientras no existe AUTH.
// BORRAR con handler/session_fake.go cuando se agrege el módulo real.
var (
	fakeCashierID = uuid.MustParse("00000000-0000-0000-0000-0000000000c1")
	fakeBranchID  = uuid.MustParse("00000000-0000-0000-0000-0000000000b1")
)
// Wire construye la cadena repository → service → handler y registra las rutas.
// La inyección va de abajo hacia arriba y cada constructor recibe interfaces.
func withPOS( router *gin.RouterGroup,findVariantUC catalogSvc.FindVariantBySKUUseCase) {
	repo := repository.NewSaleMemory()
	catAdapter := &posCatalogadapter{uc: findVariantUC}
	svc := service.NewSale(repo,catAdapter,&fakeInventory{})
	h := handler.NewSale(svc)

	resolver := handler.NewFakeSessionResolver(fakeCashierID,fakeBranchID)
	// RequireSession se aplica al grupo completo: ninguna ruta de POS que se
	// agregue después queda sin sesión.
	api := router.Group("/pos",handler.RequiereSession(resolver))
	api.POST("/sales",h.Start)
	api.POST("/sales/:id/items", h.AddItem)
	api.GET("/sale/",h.LookupVariantByCode)
	api.PATCH("/sales/:id/items/:variant_id",h.ChangeQuantity)
	api.DELETE("/sales/:id/items/:variant_id",h.RemoveItem)
	api.DELETE("/sales/:id",h.Cancel)
}

//inventory de prueba quitar cuando se cree el adaptador y se haga la comunicacion con el modulo inventario
type fakeInventory struct{}

func (f *fakeInventory) StockFor(ctx context.Context, branchID, variantID uuid.UUID) (service.Stock, error) {
	return service.Stock{Available: 10, AllowsNegative: true}, nil
}