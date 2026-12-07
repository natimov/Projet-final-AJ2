package handlers

import (
	"github.com/gin-gonic/gin"
	"meridian/back/api/database"
	"meridian/back/api/models"
	"net/http"
	"time"
)

func ConfirmerDepot(c *gin.Context) {
	id, ok := depotID(c)
	if !ok {
		return
	}
	user := c.MustGet("user").(models.User)
	result := database.DB.Model(&models.Depot{}).Where("id = ? AND utilisateur_id = ? AND statut = ? AND date_limite >= ?", id, user.ID, "approved", time.Now().Format("2006-01-02")).Updates(map[string]interface{}{"statut": "available", "notification": false})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de confirmer le dépôt"})
		return
	}
	if result.RowsAffected != 1 {
		c.JSON(409, gin.H{"error": "Dépôt impossible ou délai dépassé"})
		return
	}
	c.Status(http.StatusNoContent)
}

func GetDepotsDisponibles(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	depots := []models.Depot{}
	if database.DB.Where("statut = ? OR (statut = ? AND recuperateur_id = ?)", "available", "reserved", user.ID).Order("created_at desc").Find(&depots).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les objets"})
		return
	}
	for i := range depots {
		depots[i].Code = ""
		if depots[i].RecuperateurID != user.ID {
			depots[i].CodeBarre = ""
		}
	}
	c.JSON(200, depots)
}

func ReserverDepot(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	id, ok := depotID(c)
	if !ok {
		return
	}
	result := database.DB.Model(&models.Depot{}).Where("id = ? AND statut = ? AND utilisateur_id <> ?", id, "available", user.ID).Updates(map[string]interface{}{"statut": "reserved", "recuperateur_id": user.ID})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de réserver"})
		return
	}
	if result.RowsAffected != 1 {
		c.JSON(409, gin.H{"error": "Objet indisponible"})
		return
	}
	c.Status(http.StatusNoContent)
}
