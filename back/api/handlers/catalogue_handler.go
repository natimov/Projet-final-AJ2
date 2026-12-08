package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"meridian/back/api/database"
	"meridian/back/api/models"
)

func GetCatalogue(c *gin.Context) {
	prestations := []models.Prestation{}
	statutsPublies := []string{"publie", "publiee", "publié", "publiée", "published"}
	err := database.DB.Preload("Categorie").
		Where("LOWER(statut) IN ?", statutsPublies).
		Find(&prestations).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger le catalogue"})
		return
	}
	c.JSON(http.StatusOK, prestations)
}

func GetEvenementsPublics(c *gin.Context) {
	evenements := []models.Evenement{}
	if err := database.DB.Select("id", "type", "titre", "date_debut", "date_fin", "lieu", "nombre_places").Where("public = ?", true).Find(&evenements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les événements"})
		return
	}
	c.JSON(http.StatusOK, evenements)
}
