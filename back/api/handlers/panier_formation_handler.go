package handlers

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func formationDisponible(db *gorm.DB, userID uint, f models.Prestation) bool {
	if !contient([]string{"publie", "publiee", "publié", "publiée", "published"}, strings.ToLower(f.Statut)) || math.IsNaN(f.Prix) || math.IsInf(f.Prix, 0) || f.Prix < 0.01 || f.Prix > 99999 || f.NombrePlaces <= 0 {
		return false
	}
	date, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
	if err != nil || !date.After(time.Now()) {
		return false
	}
	var nombre int64
	if db.Model(&models.Reservation{}).Where("type_activite = ? AND activite_id = ? AND statut = ?", "offering", f.ID, "confirmed").Count(&nombre).Error != nil || nombre >= int64(f.NombrePlaces) {
		return false
	}
	var reservation models.Reservation
	err = db.Where("utilisateur_id = ? AND type_activite = ? AND activite_id = ?", userID, "offering", f.ID).First(&reservation).Error
	return errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && reservation.Statut == "cancelled")
}

func AjouterFormationPanier(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	id, ok := annonceID(c)
	if !ok {
		return
	}
	var f models.Prestation
	if database.DB.First(&f, id).Error != nil || !formationDisponible(database.DB, user.ID, f) {
		c.JSON(http.StatusConflict, gin.H{"error": "Formation indisponible"})
		return
	}
	ligne := models.PanierFormation{UtilisateurID: user.ID, PrestationID: f.ID}
	if err := database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&ligne).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible d'ajouter la formation"})
		return
	}
	c.Status(204)
}

func RetirerFormationPanier(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	result := database.DB.Where("utilisateur_id = ? AND prestation_id = ?", user.ID, c.Param("id")).Delete(&models.PanierFormation{})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de retirer la formation"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Formation introuvable"})
		return
	}
	c.Status(204)
}

func GetAchatsFormations(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	var reservations []models.Reservation
	if err := database.DB.Where("utilisateur_id = ? AND type_activite = ? AND montant_paye_centimes > 0", user.ID, "offering").Order("updated_at desc").Find(&reservations).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger vos formations"})
		return
	}
	resultat := []gin.H{}
	for _, r := range reservations {
		var f models.Prestation
		if database.DB.Unscoped().First(&f, r.ActiviteID).Error != nil {
			continue
		}
		resultat = append(resultat, gin.H{"id": r.ID, "titre": f.Nom, "date": f.Date, "lieu": f.Lieu, "prix": float64(r.MontantPayeCentimes) / 100, "statut": r.Statut})
	}
	c.JSON(200, resultat)
}
