package wire

import (
	"fmt"

	"github.com/JesusGCruz/internal/config"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	_ = cfg
	return nil
}
