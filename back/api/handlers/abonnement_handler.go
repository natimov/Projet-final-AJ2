package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

const prixPremium = int64(2000)
const prixPublicite = int64(10000)

func moisSuivant(date time.Time) time.Time {
	suivant := date.AddDate(0, 1, 0)
	if suivant.Day() != date.Day() {
		return time.Date(suivant.Year(), suivant.Month(), 0, date.Hour(), date.Minute(), date.Second(), date.Nanosecond(), date.Location())
	}
	return suivant
}

func factureAbonnement(tx *gorm.DB, user models.User, prix int64) error {
	facture := models.Facture{
		UtilisateurID: user.ID,
		Numero:        "FAC-" + uuid.NewString(),
		Description:   "Abonnement Premium - un mois",
		Montant:       float64(prix) / 100,
		Client:        strings.TrimSpace(user.Prenom + " " + user.Nom),
		Adresse:       strings.TrimSpace(user.Adresse + " " + user.Ville),
		Fictive:       true,
		Lignes:        []models.LigneFacture{{Titre: "Abonnement Premium", PrixCentimes: prix}},
	}
	return tx.Create(&facture).Error
}

func actualiserAbonnement(id uint) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		var abonnement models.Abonnement
		now := time.Now().UTC()
		err := tx.Where("id = ? AND statut = ? AND fin <= ?", id, "actif", now).First(&abonnement).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !abonnement.Renouvellement {
			if err := tx.Model(&abonnement).Update("statut", "expire").Error; err != nil {
				return err
			}
			return tx.Model(&models.Contrat{}).Where("abonnement_id = ? AND statut = ?", abonnement.ID, "resiliation_programmee").Update("statut", "resilie").Error
		}
		var user models.User
		if err := tx.First(&user, abonnement.UtilisateurID).Error; err != nil {
			return err
		}
		compte, err := portefeuille(tx, user.ID)
		if err != nil {
			return err
		}
		result := tx.Model(&models.Portefeuille{}).Where("id = ? AND solde_centimes >= ?", compte.ID, abonnement.PrixCentimes).Update("solde_centimes", gorm.Expr("solde_centimes - ?", abonnement.PrixCentimes))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			if err := tx.Model(&abonnement).Update("statut", "impaye").Error; err != nil {
				return err
			}
			return tx.Model(&models.Contrat{}).Where("abonnement_id = ? AND statut = ?", abonnement.ID, "actif").Update("statut", "impaye").Error
		}
		result = tx.Model(&models.Abonnement{}).Where("id = ? AND statut = ? AND renouvellement = ? AND fin <= ?", abonnement.ID, "actif", true, now).Updates(map[string]interface{}{"debut": now, "fin": moisSuivant(now)})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("abonnement modifié")
		}
		return factureAbonnement(tx, user, abonnement.PrixCentimes)
	})
}

func ActualiserAbonnements() {
	if err := database.DB.Model(&models.Contrat{}).Where("type = ? AND statut = ? AND fin <= ?", "publicite", "actif", time.Now().UTC()).Update("statut", "expire").Error; err != nil {
		log.Print("Actualisation des campagnes impossible : ", err)
	}
	abonnements := []models.Abonnement{}
	if database.DB.Where("statut = ? AND fin <= ?", "actif", time.Now().UTC()).Find(&abonnements).Error != nil {
		log.Print("Chargement des abonnements impossible")
		return
	}
	for _, abonnement := range abonnements {
		if err := actualiserAbonnement(abonnement.ID); err != nil {
			log.Print("Actualisation de l'abonnement impossible : ", err)
		}
	}
}

func GetAbonnement(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	var abonnement models.Abonnement
	err := database.DB.Where("utilisateur_id = ?", user.ID).First(&abonnement).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(200, nil)
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger l'abonnement"})
		return
	}
	if err := actualiserAbonnement(abonnement.ID); err != nil {
		c.JSON(500, gin.H{"error": "Impossible d'actualiser l'abonnement"})
		return
	}
	if database.DB.First(&abonnement, abonnement.ID).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger l'abonnement"})
		return
	}
	c.JSON(200, abonnement)
}

func SouscrireAbonnement(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	var abonnement models.Abonnement
	if err := database.DB.Where("utilisateur_id = ?", user.ID).First(&abonnement).Error; err == nil {
		if err := actualiserAbonnement(abonnement.ID); err != nil {
			c.JSON(500, gin.H{"error": "Impossible d'actualiser l'abonnement"})
			return
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(500, gin.H{"error": "Impossible de charger l'abonnement"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("utilisateur_id = ?", user.ID).First(&abonnement)
		if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return result.Error
		}
		if result.Error == nil && abonnement.Statut == "actif" {
			return errors.New("abonnement actif")
		}
		compte, err := portefeuille(tx, user.ID)
		if err != nil {
			return err
		}
		debit := tx.Model(&models.Portefeuille{}).Where("id = ? AND solde_centimes >= ?", compte.ID, prixPremium).Update("solde_centimes", gorm.Expr("solde_centimes - ?", prixPremium))
		if debit.Error != nil {
			return debit.Error
		}
		if debit.RowsAffected == 0 {
			return errors.New("solde insuffisant")
		}
		now := time.Now().UTC()
		if abonnement.ID == 0 {
			abonnement = models.Abonnement{UtilisateurID: user.ID, Offre: "Premium", PrixCentimes: prixPremium, Debut: now, Fin: moisSuivant(now), Renouvellement: true, Statut: "actif"}
			if err := tx.Create(&abonnement).Error; err != nil {
				return err
			}
		} else {
			result := tx.Model(&models.Abonnement{}).Where("id = ? AND statut <> ?", abonnement.ID, "actif").Updates(map[string]interface{}{"offre": "Premium", "prix_centimes": prixPremium, "debut": now, "fin": moisSuivant(now), "renouvellement": true, "statut": "actif"})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errors.New("abonnement actif")
			}
		}
		contrat := models.Contrat{UtilisateurID: user.ID, Numero: "CTR-" + uuid.NewString(), Type: "abonnement", AbonnementID: abonnement.ID, Client: strings.TrimSpace(user.Prenom + " " + user.Nom), Adresse: strings.TrimSpace(user.Adresse + " " + user.Ville), PrixCentimes: prixPremium, Debut: now, Statut: "actif", Fictif: true}
		if err := tx.Create(&contrat).Error; err != nil {
			return err
		}
		return factureAbonnement(tx, user, prixPremium)
	})
	if err != nil {
		if err.Error() == "abonnement actif" || err.Error() == "solde insuffisant" {
			c.JSON(409, gin.H{"error": err.Error()})
			return
		}
		c.JSON(500, gin.H{"error": "Impossible de souscrire à l'abonnement"})
		return
	}
	c.Status(204)
}

func ResilierAbonnement(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var abonnement models.Abonnement
		if err := tx.Where("utilisateur_id = ? AND statut = ? AND renouvellement = ? AND fin > ?", user.ID, "actif", true, time.Now().UTC()).First(&abonnement).Error; err != nil {
			return err
		}
		result := tx.Model(&models.Abonnement{}).Where("id = ? AND renouvellement = ?", abonnement.ID, true).Update("renouvellement", false)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		return tx.Model(&models.Contrat{}).Where("abonnement_id = ? AND statut = ?", abonnement.ID, "actif").Update("statut", "resiliation_programmee").Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(409, gin.H{"error": "Aucun renouvellement à résilier"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de résilier l'abonnement"})
		return
	}
	c.Status(204)
}

func GetContrats(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	contrats := []models.Contrat{}
	if database.DB.Model(&models.Contrat{}).Where("utilisateur_id = ? AND type = ? AND statut = ? AND fin <= ?", user.ID, "publicite", "actif", time.Now().UTC()).Update("statut", "expire").Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'actualiser les contrats"})
		return
	}
	if database.DB.Where("utilisateur_id = ?", user.ID).Order("created_at desc").Find(&contrats).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les contrats"})
		return
	}
	for i := range contrats {
		if strings.HasPrefix(contrats[i].Numero, "DEMO-") {
			contrats[i].Numero = "CTR-" + strings.TrimPrefix(contrats[i].Numero, "DEMO-")
		}
	}
	c.JSON(200, contrats)
}

func CreerCampagne(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	var input struct {
		ProjetID uint `json:"projet_id"`
	}
	if c.ShouldBindJSON(&input) != nil || input.ProjetID == 0 {
		c.JSON(400, gin.H{"error": "Choisissez un projet publié"})
		return
	}
	var projet models.Projet
	err := database.DB.Where("id = ? AND utilisateur_id = ? AND publie = ? AND statut_mise_en_avant = ?", input.ProjetID, user.ID, true, "acceptee").First(&projet).Error
	if err != nil || (projet.SponsoriseJusqua != nil && projet.SponsoriseJusqua.After(time.Now())) {
		c.JSON(409, gin.H{"error": "Campagne indisponible"})
		return
	}
	campagne := models.PanierCampagne{UtilisateurID: user.ID, ProjetID: projet.ID}
	if database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&campagne).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'ajouter la campagne au panier"})
		return
	}
	c.Status(204)
}

func TelechargerContrat(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	var contrat models.Contrat
	if database.DB.Where("utilisateur_id = ?", user.ID).First(&contrat, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Contrat introuvable"})
		return
	}
	if strings.HasPrefix(contrat.Numero, "DEMO-") {
		contrat.Numero = "CTR-" + strings.TrimPrefix(contrat.Numero, "DEMO-")
	}
	tmpl, err := template.New("contrat").Funcs(template.FuncMap{"prix": func(centimes int64) string { return fmt.Sprintf("%.2f", float64(centimes)/100) }}).Parse(`<html><head><meta charset="utf-8"><style>body{font-family:Arial,sans-serif;color:#244b38;padding:30px;line-height:1.6}.notice{padding:12px;background:#edf2e8}</style></head><body><h1>UpcycleConnect - Contrat {{.Numero}}</h1><p>Client : {{.Client}}<br>{{.Adresse}}</p>{{if eq .Type "publicite"}}<p>Campagne : {{.ProjetTitre}} - {{prix .PrixCentimes}} EUR pour 30 jours</p>{{if .Fin}}<p>Fin : {{.Fin.Format "02/01/2006"}}</p>{{end}}{{else}}<p>Offre : Premium - {{prix .PrixCentimes}} EUR par mois</p><p>Le renouvellement peut être arrêté depuis l'espace professionnel. L'accès reste actif jusqu'à la fin de la période payée.</p>{{end}}<p>Date de début : {{.Debut.Format "02/01/2006"}}</p></body></html>`)
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de préparer le contrat"})
		return
	}
	var html bytes.Buffer
	if tmpl.Execute(&html, contrat) != nil {
		c.JSON(500, gin.H{"error": "Impossible de préparer le contrat"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 45*time.Second)
	defer cancel()
	programme := os.Getenv("WKHTMLTOPDF_PATH")
	if programme == "" {
		programme = "wkhtmltopdf"
	}
	cmd := exec.CommandContext(ctx, programme, "--quiet", "--disable-javascript", "--disable-local-file-access", "-", "-")
	cmd.Stdin = &html
	pdf, err := cmd.Output()
	if err != nil {
		c.JSON(503, gin.H{"error": "Génération PDF indisponible : vérifiez wkhtmltopdf"})
		return
	}
	c.Header("Content-Disposition", "attachment; filename=contrat.pdf")
	c.Data(http.StatusOK, "application/pdf", pdf)
}
