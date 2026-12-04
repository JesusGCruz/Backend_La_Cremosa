package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Configuraciones globales
type Config struct {
	Database Database
	Server   Server
}

// Extraer y asignar variables de entorno
func Load() (Config, error) {
	// extraer variables de entorno
	err := godotenv.Load()
	if err != nil {
		return Config{}, fmt.Errorf("read env: %w", err)
	}

	// asignar valores con respecto a sus etiquetas
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse env: %w", err)
	}

	return cfg, nil
}
