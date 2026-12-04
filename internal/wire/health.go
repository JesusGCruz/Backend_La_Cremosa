package wire

import (
	"net/http"

	"github.com/JesusGCruz/internal/platform/database"
	"github.com/gin-gonic/gin"
)

func withHealth(db database.Provider, router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {
		if err := db.Ping(c); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "database_unavailable",
				"message": "Could not connect to the database.",
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "UP",
			"components": gin.H{
				"postgres": "UP",
			},
		})
	})
}
