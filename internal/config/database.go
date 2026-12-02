package config

import "time"

// Configuracion necesaria por la db
type Database struct {
	URL      string `env:"DATABASE_URL"`
	MaxConns int32  `env:"MAX_CONNECTIONS" envDefault:"25"`
	// pool vacio para que neon se pueda suspender
	MinConns        int32 `env:"MIN_CONNECTIONS" envDefault:"0"`
	MaxConnLifetime time.Duration
	// cerrar conexiones antes de que se suspenda neon
	MaxConnIdleTime time.Duration
}
