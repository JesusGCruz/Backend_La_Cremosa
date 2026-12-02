package config

import "time"

type DatabaseConfig struct {
	URL             string        `env:"DATABASE_URL"`
	MaxConns        int32         `env:"MAX_CONNECTIONS" envDefault:"25"`
	MinConns        int32         `env:"MIN_CONNECTIONS" envDefault:"0"` // pool vacio para que neon se pueda suspender
	MaxConnLifetime time.Duration `env:"MAX_CONN_LIFE_TIME"`
	MaxConnIdleTime time.Duration `env:"MAX_CONN_IDLE_TIME"` // cerrar conexiones antes de que se suspenda neon
}
