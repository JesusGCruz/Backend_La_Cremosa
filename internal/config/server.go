package config

import "github.com/gin-gonic/gin"

type Server struct {
	Port              string `env:"SERVER_PORT" envDefault:":8080"`
	Mode              string `env:"SERVER_MODE" envDefault:"debug"`
	GlobalMiddlewares []gin.HandlerFunc
}
