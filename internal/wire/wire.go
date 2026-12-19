package wire

import (
	"context"
	"fmt"

	"github.com/JesusGCruz/internal/config"
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/JesusGCruz/internal/platform/server"
)

// Iniciar configuraciones, conexiones y modulos
func Run() error {
	// Cargar configuraciones del sistema
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Conectar a la db con la configuracion definida
	db, err := database.Open(context.Background(), cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	router := server.NewRouter(cfg.Server)
	withHealth(db, router)

	v1 := router.Group("/api/v1")
	// Iniciar modulos
	finvariantUC:=withCatalog(db, v1)
	withInventory(db, v1)
	withPOS(v1,finvariantUC)

	if err := router.Run(cfg.Server.Port); err != nil {
		return fmt.Errorf("router run: %w", err)
	}

	return nil
}
