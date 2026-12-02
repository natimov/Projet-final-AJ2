package handlers

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

var activitesMutex sync.Mutex

func conflitPlanning(db *gorm.DB, userID uint, debut, fin time.Time, evenementID uint, formationID uint) (bool, error) {
	var evenements []models.Evenement
	if err := db.Where("salarie_id = ? AND id <> ?", userID, evenementID).Find(&evenements).Error; err != nil {
		return false, err
	}
	for _, e := range evenements {
		a, errA := time.ParseInLocation("2006-01-02T15:04", e.DateDebut, time.Local)
		b, errB := time.ParseInLocation("2006-01-02T15:04", e.DateFin, time.Local)
		if errA == nil && errB == nil && debut.Before(b) && fin.After(a) {
			return true, nil
		}
	}
	var formations []models.Prestation
	if err := db.Where("animateur_id = ? AND id <> ? AND statut = ?", userID, formationID, "published").Find(&formations).Error; err != nil {
		return false, err
	}
	for _, f := range formations {
		a, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
		if err == nil && debut.Before(a.Add(time.Duration(f.Duree)*time.Minute)) && fin.After(a) {
			return true, nil
		}
	}
	return false, nil
}

func GetPlanningSalarie(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	if user.Role != "admin" && user.Role != "salarie" {
		c.JSON(403, gin.H{"error": "Accès réservé aux salariés"})
		return
	}
	events := []models.Evenement{}
	if database.DB.Where("salarie_id = ?", user.ID).Order("date_debut asc").Find(&events).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le planning"})
		return
	}
	c.JSON(200, events)
}

func GetPlanningResponsable(c *gin.Context) {
	if !responsable(c) {
		return
	}
	events := []models.Evenement{}
	if database.DB.Where("salarie_id > 0").Order("date_debut asc").Find(&events).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le planning"})
		return
	}
	resultat := []gin.H{}
	for _, event := range events {
		var user models.User
		if err := database.DB.First(&user, event.SalarieID).Error; err != nil {
			c.JSON(500, gin.H{"error": "Impossible de charger le planning"})
			return
		}
		resultat = append(resultat, gin.H{"ID": event.ID, "source": "evenement", "titre": event.Titre, "date_debut": event.DateDebut, "date_fin": event.DateFin, "lieu": event.Lieu, "salarie_id": event.SalarieID, "salarie": strings.TrimSpace(user.Prenom + " " + user.Nom)})
	}
	var formations []models.Prestation
	if err := database.DB.Where("animateur_id > 0 AND statut IN ?", []string{"published", "completed"}).Find(&formations).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le planning"})
		return
	}
	for _, formation := range formations {
		var user models.User
		if err := database.DB.First(&user, formation.AnimateurID).Error; err != nil {
			c.JSON(500, gin.H{"error": "Impossible de charger le planning"})
			return
		}
		debut, err := time.ParseInLocation("2006-01-02T15:04", formation.Date, time.Local)
		if err != nil {
			continue
		}
		fin := debut.Add(time.Duration(formation.Duree) * time.Minute).Format("2006-01-02T15:04")
		resultat = append(resultat, gin.H{"ID": formation.ID, "source": "formation", "titre": formation.Nom, "date_debut": formation.Date, "date_fin": fin, "lieu": formation.Lieu, "salarie_id": formation.AnimateurID, "salarie": strings.TrimSpace(user.Prenom + " " + user.Nom)})
	}
	c.JSON(200, resultat)
}

func EnregistrerEvenementSalarie(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	user := c.MustGet("user").(models.User)
	if user.Role != "admin" && user.Role != "salarie" {
		c.JSON(403, gin.H{"error": "Accès réservé aux salariés"})
		return
	}
	var input models.Evenement
	if c.ShouldBindJSON(&input) != nil {
		c.JSON(400, gin.H{"error": "Données invalides"})
		return
	}
	debut, errA := time.ParseInLocation("2006-01-02T15:04", input.DateDebut, time.Local)
	fin, errB := time.ParseInLocation("2006-01-02T15:04", input.DateFin, time.Local)
	input.Titre, input.Lieu = strings.TrimSpace(input.Titre), strings.TrimSpace(input.Lieu)
	if errA != nil || errB != nil || !fin.After(debut) ||
		input.Titre == "" || len(input.Titre) > 240 ||
		input.Lieu == "" || len(input.Lieu) > 320 ||
		!contient([]string{"training", "workshop", "meeting", "conference", "office", "leave"}, input.Type) {
		c.JSON(400, gin.H{"error": "Informations de l'événement invalides"})
		return
	}
	var event models.Evenement
	if c.Request.Method == http.MethodPut {
		if database.DB.Where("salarie_id = ?", user.ID).First(&event, c.Param("id")).Error != nil {
			c.JSON(404, gin.H{"error": "Événement introuvable"})
			return
		}
	}
	conflit, err := conflitPlanning(database.DB, user.ID, debut, fin, event.ID, 0)
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de vérifier le planning"})
		return
	}
	if conflit {
		c.JSON(409, gin.H{"error": "Cet horaire chevauche une autre activité"})
		return
	}
	if c.Request.Method == http.MethodPost {
		event = models.Evenement{SalarieID: user.ID, Type: input.Type, Titre: input.Titre, DateDebut: input.DateDebut, DateFin: input.DateFin, Lieu: input.Lieu}
		err = database.DB.Create(&event).Error
	} else {
		err = database.DB.Model(&event).Updates(map[string]interface{}{"type": input.Type, "titre": input.Titre, "date_debut": input.DateDebut, "date_fin": input.DateFin, "lieu": input.Lieu}).Error
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible d'enregistrer l'événement"})
		return
	}
	c.JSON(200, event)
}

func SupprimerEvenementSalarie(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	if user.Role != "admin" && user.Role != "salarie" {
		c.JSON(403, gin.H{"error": "Accès réservé aux salariés"})
		return
	}
	result := database.DB.Where("id = ? AND salarie_id = ?", c.Param("id"), user.ID).Delete(&models.Evenement{})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de supprimer l'événement"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Événement introuvable"})
		return
	}
	c.Status(http.StatusNoContent)
}
