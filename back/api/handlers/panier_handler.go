package handlers

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func portefeuille(db *gorm.DB, userID uint) (models.Portefeuille, error) {
	initial := models.Portefeuille{UtilisateurID: userID, SoldeCentimes: 100000}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&initial).Error; err != nil {
		return initial, err
	}
	var compte models.Portefeuille
	err := db.Where("utilisateur_id = ?", userID).First(&compte).Error
	return compte, err
}

func GetPortefeuille(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	compte, err := portefeuille(database.DB, user.ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le portefeuille"})
		return
	}
	c.JSON(200, gin.H{"solde_centimes": compte.SoldeCentimes})
}

func RechargerPortefeuille(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	var input struct {
		MontantCentimes int64 `json:"montant_centimes"`
	}
	if c.ShouldBindJSON(&input) != nil || input.MontantCentimes < 100 || input.MontantCentimes > 1000000 {
		c.JSON(400, gin.H{"error": "Choisissez un montant entre 1 et 10 000 euros"})
		return
	}
	compte, err := portefeuille(database.DB, user.ID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le portefeuille"})
		return
	}
	result := database.DB.Model(&models.Portefeuille{}).Where("id = ? AND solde_centimes <= ?", compte.ID, 100000000-input.MontantCentimes).Update("solde_centimes", gorm.Expr("solde_centimes + ?", input.MontantCentimes))
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de recharger le portefeuille"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(400, gin.H{"error": "Solde maximum atteint"})
		return
	}
	c.Status(204)
}

func GetPanier(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	articles := []models.PanierArticle{}
	if database.DB.Where("utilisateur_id = ?", user.ID).Order("id desc").Find(&articles).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le panier"})
		return
	}
	resultat := []gin.H{}
	for _, article := range articles {
		var annonce models.Annonce
		err := database.DB.First(&annonce, article.AnnonceID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resultat = append(resultat, gin.H{"annonce_id": article.AnnonceID, "disponible": false})
			continue
		}
		if err != nil {
			c.JSON(500, gin.H{"error": "Impossible de charger le panier"})
			return
		}
		resultat = append(resultat, gin.H{"annonce_id": annonce.ID, "titre": annonce.Titre, "prix": annonce.Prix, "lieu": annonce.Lieu, "photos": annonce.Photos, "disponible": annonce.Statut == "approved" && annonce.Type == "sale" && annonce.UtilisateurID != user.ID})
	}
	var campagnes []models.PanierCampagne
	if database.DB.Where("utilisateur_id = ?", user.ID).Find(&campagnes).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le panier"})
		return
	}
	for _, campagne := range campagnes {
		var projet models.Projet
		err := database.DB.Where("id = ? AND utilisateur_id = ?", campagne.ProjetID, user.ID).First(&projet).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(500, gin.H{"error": "Impossible de charger le panier"})
			return
		}
		disponible := err == nil && projet.Publie && projet.StatutMiseEnAvant == "acceptee" && (projet.SponsoriseJusqua == nil || !projet.SponsoriseJusqua.After(time.Now()))
		resultat = append(resultat, gin.H{"type": "campagne", "projet_id": campagne.ProjetID, "titre": "Campagne : " + projet.Titre, "prix": float64(prixPublicite) / 100, "disponible": disponible})
	}
	var formations []models.PanierFormation
	if err := database.DB.Where("utilisateur_id = ?", user.ID).Find(&formations).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger le panier"})
		return
	}
	for _, ligne := range formations {
		var formation models.Prestation
		err := database.DB.First(&formation, ligne.PrestationID).Error
		disponible := err == nil && formationDisponible(database.DB, user.ID, formation)
		resultat = append(resultat, gin.H{"type": "formation", "formation_id": ligne.PrestationID, "titre": formation.Nom, "prix": formation.Prix, "lieu": formation.Lieu, "disponible": disponible})
	}
	c.JSON(200, resultat)
}

func RetirerCampagnePanier(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	result := database.DB.Where("utilisateur_id = ? AND projet_id = ?", user.ID, c.Param("id")).Delete(&models.PanierCampagne{})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de retirer la campagne"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Campagne introuvable"})
		return
	}
	c.Status(204)
}

func AjouterPanier(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	id, ok := annonceID(c)
	if !ok {
		return
	}
	var annonce models.Annonce
	if database.DB.Where("id = ? AND statut = ? AND type = ? AND utilisateur_id <> ?", id, "approved", "sale", user.ID).First(&annonce).Error != nil {
		c.JSON(404, gin.H{"error": "Annonce indisponible"})
		return
	}
	article := models.PanierArticle{UtilisateurID: user.ID, AnnonceID: annonce.ID}
	if database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&article).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'ajouter l'objet au panier"})
		return
	}
	c.Status(204)
}

func RetirerPanier(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	result := database.DB.Where("utilisateur_id = ? AND annonce_id = ?", user.ID, c.Param("id")).Delete(&models.PanierArticle{})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de retirer l'objet"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Objet introuvable dans le panier"})
		return
	}
	c.Status(204)
}

func GetMesAchats(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	achats := []models.Annonce{}
	if database.DB.Where("acquereur_id = ? AND statut = ? AND type = ?", user.ID, "sold", "sale").Order("updated_at desc").Find(&achats).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger vos achats"})
		return
	}
	c.JSON(200, achats)
}

func PayerPanier(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	user, ok := acheteur(c)
	if !ok {
		return
	}
	var facture models.Facture
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var articles []models.PanierArticle
		var campagnes []models.PanierCampagne
		var formations []models.PanierFormation
		if err := tx.Where("utilisateur_id = ?", user.ID).Find(&articles).Error; err != nil {
			return err
		}
		if err := tx.Where("utilisateur_id = ?", user.ID).Find(&campagnes).Error; err != nil {
			return err
		}
		if err := tx.Where("utilisateur_id = ?", user.ID).Find(&formations).Error; err != nil {
			return err
		}
		if len(articles) == 0 && len(campagnes) == 0 && len(formations) == 0 {
			return errors.New("panier vide")
		}
		if len(articles)+len(campagnes)+len(formations) > 100 {
			return errors.New("panier trop grand")
		}
		var lignes []models.LigneFacture
		var annonces []models.Annonce
		var projets []models.Projet
		var activites []models.Prestation
		var total int64
		for _, article := range articles {
			var annonce models.Annonce
			if err := tx.Where("id = ? AND statut = ? AND type = ? AND utilisateur_id <> ?", article.AnnonceID, "approved", "sale", user.ID).First(&annonce).Error; err != nil {
				return errors.New("objet indisponible")
			}
			if math.IsNaN(annonce.Prix) || math.IsInf(annonce.Prix, 0) || annonce.Prix < 0.01 || annonce.Prix > 99999 {
				return errors.New("prix invalide")
			}
			prix := int64(math.Round(annonce.Prix * 100))
			total += prix
			lignes = append(lignes, models.LigneFacture{Titre: annonce.Titre, PrixCentimes: prix, Type: "Annonce", AuteurID: annonce.UtilisateurID})
			annonces = append(annonces, annonce)
		}
		for _, campagne := range campagnes {
			if user.Role != "professionnel" && user.Role != "admin" {
				return errors.New("campagne indisponible")
			}
			var projet models.Projet
			if err := tx.Where("id = ? AND utilisateur_id = ? AND publie = ? AND statut_mise_en_avant = ?", campagne.ProjetID, user.ID, true, "acceptee").First(&projet).Error; err != nil {
				return errors.New("campagne indisponible")
			}
			if projet.SponsoriseJusqua != nil && projet.SponsoriseJusqua.After(time.Now()) {
				return errors.New("campagne indisponible")
			}
			projets = append(projets, projet)
			total += prixPublicite
			lignes = append(lignes, models.LigneFacture{Titre: "Campagne publicitaire : " + projet.Titre, PrixCentimes: prixPublicite})
		}
		for _, ligne := range formations {
			var formation models.Prestation
			if tx.First(&formation, ligne.PrestationID).Error != nil || !formationDisponible(tx, user.ID, formation) {
				return errors.New("formation indisponible")
			}
			prix := int64(math.Round(formation.Prix * 100))
			total += prix
			lignes = append(lignes, models.LigneFacture{Titre: formation.Nom, PrixCentimes: prix, Type: "Activité", AuteurID: formation.AnimateurID})
			activites = append(activites, formation)
		}
		compte, err := portefeuille(tx, user.ID)
		if err != nil {
			return err
		}
		result := tx.Model(&models.Portefeuille{}).Where("id = ? AND solde_centimes >= ?", compte.ID, total).Update("solde_centimes", gorm.Expr("solde_centimes - ?", total))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("solde insuffisant")
		}
		for _, formation := range activites {
			maintenant := time.Now()
			prix := int64(math.Round(formation.Prix * 100))
			var reservation models.Reservation
			err := tx.Where("utilisateur_id = ? AND type_activite = ? AND activite_id = ?", user.ID, "offering", formation.ID).First(&reservation).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				reservation = models.Reservation{UtilisateurID: user.ID, TypeActivite: "offering", ActiviteID: formation.ID, Statut: "confirmed", ConfirmeeLe: &maintenant, MontantPayeCentimes: prix}
				if err := tx.Create(&reservation).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else if err := tx.Model(&reservation).Updates(map[string]interface{}{"statut": "confirmed", "confirmee_le": maintenant, "montant_paye_centimes": prix}).Error; err != nil {
				return err
			}
		}
		for _, annonce := range annonces {
			prix := int64(math.Round(annonce.Prix * 100))
			commission := (prix*5 + 50) / 100
			result := tx.Model(&models.Annonce{}).Where("id = ? AND statut = ? AND type = ?", annonce.ID, "approved", "sale").Updates(map[string]interface{}{"statut": "sold", "acquereur_id": user.ID, "notification": true, "commission_centimes": commission, "vendu_le": time.Now()})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errors.New("objet indisponible")
			}
			vendeur, err := portefeuille(tx, annonce.UtilisateurID)
			if err != nil {
				return err
			}
			if err := tx.Model(&vendeur).Update("solde_centimes", gorm.Expr("solde_centimes + ?", prix-commission)).Error; err != nil {
				return err
			}
			cle := fmt.Sprintf("vente:%d", annonce.ID)
			if err := notifierDans(tx, annonce.UtilisateurID, cle, fmt.Sprintf("Votre annonce « %s » a été vendue. Montant reçu : %.2f € après commission.", annonce.Titre, float64(prix-commission)/100)); err != nil {
				return err
			}
			if err := notifierDans(tx, user.ID, fmt.Sprintf("achat:%d", annonce.ID), "Votre achat « "+annonce.Titre+" » est confirmé."); err != nil {
				return err
			}
		}
		for _, projet := range projets {
			now := time.Now().UTC()
			fin := now.AddDate(0, 0, 30)
			result := tx.Model(&models.Projet{}).Where("id = ? AND utilisateur_id = ? AND publie = ? AND statut_mise_en_avant = ? AND (sponsorise_jusqua IS NULL OR sponsorise_jusqua <= ?)", projet.ID, user.ID, true, "acceptee", now).Updates(map[string]interface{}{"sponsorise_jusqua": fin, "statut_mise_en_avant": "utilisee"})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errors.New("campagne indisponible")
			}
			contrat := models.Contrat{UtilisateurID: user.ID, Numero: "CTR-" + uuid.NewString(), Type: "publicite", ProjetID: projet.ID, ProjetTitre: projet.Titre, Client: strings.TrimSpace(user.Prenom + " " + user.Nom), Adresse: strings.TrimSpace(user.Adresse + " " + user.Ville), PrixCentimes: prixPublicite, Debut: now, Fin: &fin, Statut: "actif", Fictif: true}
			if err := tx.Create(&contrat).Error; err != nil {
				return err
			}
			if err := notifierDans(tx, user.ID, fmt.Sprintf("campagne:%d", contrat.ID), "Votre campagne pour « "+projet.Titre+" » est active pendant 30 jours."); err != nil {
				return err
			}
		}
		facture = models.Facture{UtilisateurID: user.ID, Numero: "FAC-" + uuid.NewString(), Description: "Paiement du panier", Montant: float64(total) / 100, Client: strings.TrimSpace(user.Prenom + " " + user.Nom), Adresse: strings.TrimSpace(user.Adresse + " " + user.Ville), Fictive: true, Lignes: lignes}
		if err := tx.Create(&facture).Error; err != nil {
			return err
		}
		if err := tx.Where("utilisateur_id = ?", user.ID).Delete(&models.PanierArticle{}).Error; err != nil {
			return err
		}
		if err := tx.Where("utilisateur_id = ?", user.ID).Delete(&models.PanierCampagne{}).Error; err != nil {
			return err
		}
		return tx.Where("utilisateur_id = ?", user.ID).Delete(&models.PanierFormation{}).Error
	})
	if err != nil {
		switch err.Error() {
		case "panier vide", "panier trop grand", "objet indisponible", "prix invalide", "solde insuffisant", "campagne indisponible", "formation indisponible":
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(500, gin.H{"error": "Impossible de confirmer le paiement"})
		}
		return
	}
	c.JSON(201, facture)
}
