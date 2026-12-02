package wire

import (
	"context"
	"fmt"

	"github.com/JesusGCruz/internal/catalog"
	"github.com/JesusGCruz/internal/config"
	"github.com/JesusGCruz/internal/platform/database"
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

	// Iniciar modulo de productos
	catalog.Wire(db)
	// inventory.Wire(db)
	// pos.Wire(db)

	return nil
}
