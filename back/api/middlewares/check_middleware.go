package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"meridian/back/api/models"
)

func CheckRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.MustGet("user").(models.User)
		if user.Role != "admin" && user.Role != "salarie" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé au service Check"})
			c.Abort()
			return
		}
		c.Next()
	}
}
