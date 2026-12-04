package server

import (
	"github.com/JesusGCruz/internal/config"
	"github.com/gin-gonic/gin"
)

func NewRouter(cfg config.Server) *gin.Engine {
	gin.SetMode(cfg.Mode)
	router := gin.Default()
	
	return router
}
