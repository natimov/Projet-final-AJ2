package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"meridian/back/api/database"
	"meridian/back/api/models"
)

func GetMesReservations(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	reservations := []models.Reservation{}
	if err := database.DB.Where("utilisateur_id = ? AND statut IN ?", utilisateur.ID, []string{"confirmed", "waiting"}).Find(&reservations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les réservations"})
		return
	}
	resultat := []gin.H{}
	for _, reservation := range reservations {
		activite := gin.H{"id": reservation.ID, "type": reservation.TypeActivite, "activite_id": reservation.ActiviteID, "statut": reservation.Statut, "confirmee_le": reservation.ConfirmeeLe}
		if reservation.TypeActivite == "offering" {
			var prestation models.Prestation
			if database.DB.First(&prestation, reservation.ActiviteID).Error == nil {
				activite["titre"], activite["date"], activite["lieu"], activite["duree"] = prestation.Nom, prestation.Date, prestation.Lieu, prestation.Duree
				activite["description"] = prestation.Description
			}
		} else {
			var evenement models.Evenement
			if database.DB.First(&evenement, reservation.ActiviteID).Error == nil {
				activite["titre"], activite["date"], activite["lieu"] = evenement.Titre, evenement.DateDebut, evenement.Lieu
				activite["date_fin"] = evenement.DateFin
			}
		}
		resultat = append(resultat, activite)
	}
	c.JSON(http.StatusOK, resultat)
}

func CreateReservation(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	utilisateur := c.MustGet("user").(models.User)
	var donnees struct {
		Type       string `json:"type"`
		ActiviteID uint   `json:"activite_id"`
	}
	if err := c.ShouldBindJSON(&donnees); err != nil || donnees.ActiviteID == 0 || !contient([]string{"offering", "event"}, donnees.Type) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Activité invalide"})
		return
	}
	var reservation models.Reservation
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		places := 0
		if donnees.Type == "offering" {
			var prestation models.Prestation
			if tx.First(&prestation, donnees.ActiviteID).Error != nil || !contient([]string{"publie", "publiee", "publié", "publiée", "published"}, strings.ToLower(prestation.Statut)) {
				return errors.New("introuvable")
			}
			if prestation.Prix != 0 {
				return errors.New("paiement")
			}
			if prestation.AnimateurID != 0 {
				debut, err := time.ParseInLocation("2006-01-02T15:04", prestation.Date, time.Local)
				if err != nil || !debut.After(time.Now()) {
					return errors.New("terminee")
				}
			}
			places = prestation.NombrePlaces
		} else {
			var evenement models.Evenement
			if tx.First(&evenement, donnees.ActiviteID).Error != nil || !evenement.Public {
				return errors.New("introuvable")
			}
			places = evenement.NombrePlaces
		}
		var nombre int64
		if err := tx.Model(&models.Reservation{}).Where("type_activite = ? AND activite_id = ? AND statut = ?", donnees.Type, donnees.ActiviteID, "confirmed").Count(&nombre).Error; err != nil {
			return err
		}
		var existante models.Reservation
		recherche := tx.Where("utilisateur_id = ? AND type_activite = ? AND activite_id = ?", utilisateur.ID, donnees.Type, donnees.ActiviteID).First(&existante)
		if recherche.Error != nil && !errors.Is(recherche.Error, gorm.ErrRecordNotFound) {
			return recherche.Error
		}
		if recherche.Error == nil && contient([]string{"confirmed", "waiting"}, existante.Statut) {
			return errors.New("doublon")
		}
		if places <= 0 {
			return errors.New("complet")
		}
		statut := "confirmed"
		var confirmee *time.Time
		maintenant := time.Now()
		if nombre >= int64(places) {
			statut = "waiting"
		} else {
			confirmee = &maintenant
		}
		if recherche.Error == nil {
			reservation = existante
			return tx.Model(&reservation).Updates(map[string]interface{}{"statut": statut, "confirmee_le": confirmee, "montant_paye_centimes": 0}).Error
		}
		reservation = models.Reservation{UtilisateurID: utilisateur.ID, TypeActivite: donnees.Type, ActiviteID: donnees.ActiviteID, Statut: statut, ConfirmeeLe: confirmee}
		return tx.Create(&reservation).Error
	})
	if err != nil {
		switch err.Error() {
		case "introuvable":
			c.JSON(http.StatusNotFound, gin.H{"error": "Activité introuvable"})
		case "doublon":
			c.JSON(http.StatusConflict, gin.H{"error": "Vous avez déjà réservé"})
		case "complet":
			c.JSON(http.StatusConflict, gin.H{"error": "Activité complète"})
		case "paiement":
			c.JSON(http.StatusConflict, gin.H{"error": "Ajoutez cette activité au panier"})
		case "terminee":
			c.JSON(http.StatusConflict, gin.H{"error": "Les inscriptions à cette activité sont terminées"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de réserver"})
		}
		return
	}
	c.JSON(http.StatusCreated, reservation)
}

func CancelReservation(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	utilisateur := c.MustGet("user").(models.User)
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Réservation introuvable"})
		return
	}
	var promue models.Reservation
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		var reservation models.Reservation
		if err := tx.Where("id = ? AND utilisateur_id = ? AND statut IN ?", id, utilisateur.ID, []string{"confirmed", "waiting"}).First(&reservation).Error; err != nil {
			return err
		}
		if reservation.MontantPayeCentimes > 0 {
			var prestation models.Prestation
			if err := tx.First(&prestation, reservation.ActiviteID).Error; err != nil {
				return err
			}
			debut, err := time.ParseInLocation("2006-01-02T15:04", prestation.Date, time.Local)
			if err != nil || !debut.After(time.Now()) {
				return errors.New("commencee")
			}
		}
		etaitConfirmee := reservation.Statut == "confirmed"
		if err := rembourserReservation(tx, reservation); err != nil {
			return err
		}
		if err := tx.Model(&reservation).Updates(map[string]interface{}{"statut": "cancelled"}).Error; err != nil {
			return err
		}
		if !etaitConfirmee {
			return nil
		}
		var suivante models.Reservation
		err := tx.Where("type_activite = ? AND activite_id = ? AND statut = ?", reservation.TypeActivite, reservation.ActiviteID, "waiting").Order("updated_at asc, id asc").First(&suivante).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		maintenant := time.Now()
		if err := tx.Model(&suivante).Updates(map[string]interface{}{"statut": "confirmed", "confirmee_le": maintenant}).Error; err != nil {
			return err
		}
		promue = suivante
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Réservation introuvable"})
		return
	}
	if err != nil && err.Error() == "commencee" {
		c.JSON(http.StatusConflict, gin.H{"error": "Cette activité a déjà commencé"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'annuler la réservation"})
		return
	}
	if promue.ID != 0 {
		notifier(promue.UtilisateurID, "promotion:"+strconv.Itoa(int(promue.ID))+":"+time.Now().Format(time.RFC3339Nano), "Une place s'est libérée : votre inscription est confirmée.")
	}
	c.Status(http.StatusNoContent)
}

func rembourserReservation(tx *gorm.DB, reservation models.Reservation) error {
	if reservation.MontantPayeCentimes <= 0 {
		return nil
	}
	compte, err := portefeuille(tx, reservation.UtilisateurID)
	if err != nil {
		return err
	}
	return tx.Model(&compte).Update("solde_centimes", gorm.Expr("solde_centimes + ?", reservation.MontantPayeCentimes)).Error
}
