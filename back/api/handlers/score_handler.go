package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"meridian/back/api/database"
	"meridian/back/api/models"
)

func GetUpcyclingScore(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	depots := []models.Depot{}

	err := database.DB.Select("poids").
		Where("utilisateur_id = ? AND statut = ?", utilisateur.ID, "recovered").
		Find(&depots).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger le score"})
		return
	}

	poids := 0.0
	for _, depot := range depots {
		poids += depot.Poids
	}

	score := float64(len(depots))*10 + poids
	badge := ""
	if score >= 1000 {
		badge = "ecoAmbassador"
	} else if score >= 500 {
		badge = "ecoArtisan"
	} else if score >= 200 {
		badge = "ecoActor"
	} else if score > 0 {
		badge = "beginner"
	}

	var co2 interface{}
	if len(depots) == 0 {
		co2 = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"score":      score,
		"objets":     len(depots),
		"dechets_kg": poids,
		"co2_kg":     co2,
		"badge":      badge,
	})
}
