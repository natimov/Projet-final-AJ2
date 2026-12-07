package handlers

import (
	"log"
	"time"

	"gorm.io/gorm"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func ActualiserActivites() {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	if err := publierConseilsPrevus(); err != nil {
		log.Print("Publication des conseils impossible : ", err)
	}
	var formations []models.Prestation
	if err := database.DB.Where("statut = ? AND animateur_id > 0", "published").Find(&formations).Error; err != nil {
		log.Print("Chargement des formations impossible : ", err)
		return
	}
	for _, f := range formations {
		debut, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
		if err != nil || debut.Add(time.Duration(f.Duree)*time.Minute).After(time.Now()) {
			continue
		}
		err = database.DB.Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&models.Prestation{}).Where("id = ? AND statut = ?", f.ID, "published").Update("statut", "completed")
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return nil
			}
			return tx.Model(&models.Reservation{}).Where("type_activite = ? AND activite_id = ? AND statut = ?", "offering", f.ID, "waiting").Update("statut", "cancelled").Error
		})
		if err != nil {
			log.Print("Clôture de formation impossible : ", err)
		}
	}
}

func DemarrerTaches() {
	go func() {
		ActualiserActivites()
		ActualiserAbonnements()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			ActualiserActivites()
			ActualiserAbonnements()
		}
	}()
	go func() {
		rappels()
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			rappels()
		}
	}()
}
