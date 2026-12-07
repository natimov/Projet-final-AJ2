package handlers

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func notifier(userID uint, cle, message string) error {
	return notifierDans(database.DB, userID, cle, message)
}

func notifierDans(db *gorm.DB, userID uint, cle, message string) error {
	if userID == 0 {
		return nil
	}
	n := models.Notification{UtilisateurID: userID, Cle: cle, Message: message}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&n).Error
}

func GetNotifications(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	notifications := []models.Notification{}
	if database.DB.Where("utilisateur_id = ?", user.ID).Order("created_at desc").Limit(100).Find(&notifications).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les notifications"})
		return
	}
	c.JSON(200, notifications)
}

func LireNotification(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	result := database.DB.Model(&models.Notification{}).Where("id = ? AND utilisateur_id = ?", c.Param("id"), user.ID).Update("lue", true)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de modifier la notification"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Notification introuvable"})
		return
	}
	c.Status(204)
}

func rappels() {
	now := time.Now()
	var events []models.Evenement
	if database.DB.Where("salarie_id > 0").Find(&events).Error == nil {
		for _, e := range events {
			date, err := time.ParseInLocation("2006-01-02T15:04", e.DateDebut, time.Local)
			if err == nil && date.After(now) && !date.After(now.Add(24*time.Hour)) {
				notifier(e.SalarieID, "event:"+strconv.Itoa(int(e.ID))+":"+e.DateDebut, "Rappel : "+e.Titre+" le "+e.DateDebut+" à "+e.Lieu)
			}
		}
	}
	var formations []models.Prestation
	if database.DB.Where("statut = ? AND animateur_id > 0", "published").Find(&formations).Error == nil {
		for _, f := range formations {
			date, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
			if err != nil || !date.After(now) || date.After(now.Add(24*time.Hour)) {
				continue
			}
			key := "formation:" + strconv.Itoa(int(f.ID)) + ":" + f.Date
			message := "Rappel : " + f.Nom + " le " + f.Date + " à " + f.Lieu
			notifier(f.AnimateurID, key, message)
			var reservations []models.Reservation
			if database.DB.Where("type_activite = ? AND activite_id = ? AND statut = ?", "offering", f.ID, "confirmed").Find(&reservations).Error == nil {
				for _, r := range reservations {
					notifier(r.UtilisateurID, key, message)
				}
			}
		}
	}
	envoyerFactures()
	envoyerPush()
}
