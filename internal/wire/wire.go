package wire

import (
	"context"
	"fmt"

	"github.com/JesusGCruz/internal/catalog"
	"github.com/JesusGCruz/internal/config"
	"github.com/JesusGCruz/internal/platform/database"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.Open(context.Background(), cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	catalog.Wire(db)

	return nil
}
