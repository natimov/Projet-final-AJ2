package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func UpdateProfile(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	var donnees struct {
		Nom       string `json:"nom"`
		Prenom    string `json:"prenom"`
		Telephone string `json:"telephone"`
		Adresse   string `json:"adresse"`
		Ville     string `json:"ville"`
	}
	if err := c.ShouldBindJSON(&donnees); err != nil ||
		strings.TrimSpace(donnees.Nom) == "" || strings.TrimSpace(donnees.Prenom) == "" ||
		len(donnees.Nom) > 120 || len(donnees.Prenom) > 120 ||
		len(donnees.Telephone) > 40 || len(donnees.Adresse) > 255 || len(donnees.Ville) > 120 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Informations invalides"})
		return
	}
	modifications := map[string]interface{}{
		"nom":       strings.TrimSpace(donnees.Nom),
		"prenom":    strings.TrimSpace(donnees.Prenom),
		"telephone": strings.TrimSpace(donnees.Telephone),
		"adresse":   strings.TrimSpace(donnees.Adresse),
		"ville":     strings.TrimSpace(donnees.Ville),
	}
	if err := database.DB.Model(&utilisateur).Updates(modifications).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier le profil"})
		return
	}
	c.JSON(http.StatusOK, utilisateur)
}

func CompleteTutorial(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if err := database.DB.Model(&utilisateur).Update("tutoriel_vu", true).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer le tutoriel"})
		return
	}
	c.JSON(http.StatusOK, utilisateur)
}
