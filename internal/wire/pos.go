package wire

import (
	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

func withPOS(db database.Provider, router *gin.RouterGroup) {}