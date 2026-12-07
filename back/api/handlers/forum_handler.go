package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func moderateur(c *gin.Context) bool {
	user := c.MustGet("user").(models.User)
	if user.Role == "admin" || user.Role == "salarie" {
		return true
	}
	c.JSON(403, gin.H{"error": "Accès réservé aux modérateurs"})
	return false
}

func GetSujetsForum(c *gin.Context) {
	sujets := []models.ForumSujet{}
	if database.DB.Order("created_at desc").Find(&sujets).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les discussions"})
		return
	}
	c.JSON(200, sujets)
}

func CreerSujetForum(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var input struct {
		Titre   string `json:"titre"`
		Contenu string `json:"contenu"`
	}
	if c.ShouldBindJSON(&input) != nil {
		c.JSON(400, gin.H{"error": "Données invalides"})
		return
	}
	input.Titre, input.Contenu = strings.TrimSpace(input.Titre), strings.TrimSpace(input.Contenu)
	if input.Titre == "" || len(input.Titre) > 240 || input.Contenu == "" || len(input.Contenu) > 10000 {
		c.JSON(400, gin.H{"error": "Titre ou message invalide"})
		return
	}
	sujet := models.ForumSujet{Titre: input.Titre, AuteurID: user.ID, Auteur: strings.TrimSpace(user.Prenom + " " + user.Nom)}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&sujet).Error; err != nil {
			return err
		}
		return tx.Create(&models.ForumMessage{SujetID: sujet.ID, AuteurID: user.ID, Auteur: sujet.Auteur, Contenu: input.Contenu}).Error
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de créer la discussion"})
		return
	}
	c.JSON(201, sujet)
}

func GetMessagesForum(c *gin.Context) {
	var sujet models.ForumSujet
	if database.DB.First(&sujet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Discussion introuvable"})
		return
	}
	messages := []models.ForumMessage{}
	if database.DB.Where("sujet_id = ?", sujet.ID).Order("created_at asc").Find(&messages).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les messages"})
		return
	}
	c.JSON(200, gin.H{"sujet": sujet, "messages": messages})
}

func CreerMessageForum(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var sujet models.ForumSujet
	if database.DB.First(&sujet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Discussion introuvable"})
		return
	}
	if sujet.Verrouille {
		c.JSON(403, gin.H{"error": "Cette discussion est verrouillée"})
		return
	}
	var input struct {
		Contenu string `json:"contenu"`
	}
	if c.ShouldBindJSON(&input) != nil || strings.TrimSpace(input.Contenu) == "" || len(input.Contenu) > 10000 {
		c.JSON(400, gin.H{"error": "Message invalide"})
		return
	}
	message := models.ForumMessage{SujetID: sujet.ID, AuteurID: user.ID, Auteur: strings.TrimSpace(user.Prenom + " " + user.Nom), Contenu: strings.TrimSpace(input.Contenu)}
	if database.DB.Create(&message).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'envoyer le message"})
		return
	}
	c.JSON(201, message)
}

func ModifierMessageForum(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var message models.ForumMessage
	if database.DB.First(&message, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Message introuvable"})
		return
	}
	if message.AuteurID != user.ID {
		c.JSON(403, gin.H{"error": "Modification non autorisée"})
		return
	}
	var input struct {
		Contenu string `json:"contenu"`
	}
	if c.ShouldBindJSON(&input) != nil || strings.TrimSpace(input.Contenu) == "" || len(input.Contenu) > 10000 {
		c.JSON(400, gin.H{"error": "Message invalide"})
		return
	}
	err := database.DB.Model(&message).Update("contenu", strings.TrimSpace(input.Contenu)).Error
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de modifier le message"})
		return
	}
	c.JSON(200, message)
}

func SignalerMessageForum(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var message models.ForumMessage
	if database.DB.First(&message, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Message introuvable"})
		return
	}
	if message.AuteurID == user.ID {
		c.JSON(403, gin.H{"error": "Vous ne pouvez pas signaler votre propre message"})
		return
	}
	var input struct {
		Motif string `json:"motif"`
	}
	if c.ShouldBindJSON(&input) != nil || !contient([]string{"spam", "publicite", "offensant", "harcelement", "inapproprie", "hors_sujet"}, input.Motif) {
		c.JSON(400, gin.H{"error": "Motif invalide"})
		return
	}
	var nombre int64
	if err := database.DB.Model(&models.ForumSignalement{}).Where("message_id = ? AND auteur_id = ? AND statut IN ?", message.ID, user.ID, []string{"nouveau", "analyse", "valide"}).Count(&nombre).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de vérifier le signalement"})
		return
	}
	if nombre > 0 {
		c.JSON(409, gin.H{"error": "Vous avez déjà signalé ce message"})
		return
	}
	signalement := models.ForumSignalement{MessageID: message.ID, AuteurID: user.ID, Motif: input.Motif, Statut: "nouveau"}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&signalement).Error; err != nil {
			return err
		}
		var admins []models.User
		if err := tx.Where("role = ? AND statut_compte = ?", "admin", "actif").Find(&admins).Error; err != nil {
			return err
		}
		for _, admin := range admins {
			n := models.Notification{UtilisateurID: admin.ID, Cle: "forum-signalement:" + strconv.FormatUint(uint64(signalement.ID), 10), Message: "Un message du forum a été signalé."}
			if err := tx.Create(&n).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible d'envoyer le signalement"})
		return
	}
	c.JSON(201, signalement)
}

func SupprimerMessageForum(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var message models.ForumMessage
	if database.DB.First(&message, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Message introuvable"})
		return
	}
	if user.Role != "admin" && message.AuteurID != user.ID {
		c.JSON(403, gin.H{"error": "Suppression non autorisée"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&message).Error; err != nil {
			return err
		}
		if message.AuteurID != user.ID {
			return tx.Create(&models.ForumModeration{ModerateurID: user.ID, MessageID: message.ID, SujetID: message.SujetID, Action: "supprimer"}).Error
		}
		return nil
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de supprimer le message"})
		return
	}
	c.Status(http.StatusNoContent)
}

func SupprimerSujetForum(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	if user.Role != "admin" {
		c.JSON(403, gin.H{"error": "Accès réservé aux administrateurs"})
		return
	}
	var sujet models.ForumSujet
	if database.DB.First(&sujet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Discussion introuvable"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("sujet_id = ?", sujet.ID).Delete(&models.ForumMessage{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&sujet).Error; err != nil {
			return err
		}
		return tx.Create(&models.ForumModeration{ModerateurID: user.ID, SujetID: sujet.ID, Action: "suppression discussion"}).Error
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de supprimer la discussion"})
		return
	}
	c.Status(http.StatusNoContent)
}

func GetSignalementsForum(c *gin.Context) {
	if !moderateur(c) {
		return
	}
	rapports := []models.ForumSignalement{}
	if database.DB.Order("created_at desc").Find(&rapports).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les signalements"})
		return
	}
	resultat := []gin.H{}
	for _, r := range rapports {
		var message models.ForumMessage
		database.DB.Unscoped().First(&message, r.MessageID)
		resultat = append(resultat, gin.H{"signalement": r, "message": message})
	}
	c.JSON(200, resultat)
}

func GetHistoriqueForum(c *gin.Context) {
	if !moderateur(c) {
		return
	}
	historique := []models.ForumModeration{}
	if database.DB.Order("created_at desc").Find(&historique).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger l'historique"})
		return
	}
	c.JSON(200, historique)
}

func TraiterSignalementForum(c *gin.Context) {
	if !moderateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	var input struct {
		Action string `json:"action"`
		Motif  string `json:"motif"`
		Jours  int    `json:"jours"`
	}
	if c.ShouldBindJSON(&input) != nil || !contient([]string{"analyse", "valider", "rejeter", "supprimer", "suspendre"}, input.Action) || input.Jours < 0 || input.Jours > 365 {
		c.JSON(400, gin.H{"error": "Décision invalide"})
		return
	}
	var signalement models.ForumSignalement
	if database.DB.First(&signalement, c.Param("id")).Error != nil || contient([]string{"traite", "rejete"}, signalement.Statut) {
		c.JSON(404, gin.H{"error": "Signalement introuvable ou déjà traité"})
		return
	}
	var message models.ForumMessage
	if database.DB.Unscoped().First(&message, signalement.MessageID).Error != nil {
		c.JSON(404, gin.H{"error": "Message introuvable"})
		return
	}
	if input.Action == "suspendre" && (input.Jours < 1 || strings.TrimSpace(input.Motif) == "") {
		c.JSON(400, gin.H{"error": "Indiquez le motif et la durée de suspension"})
		return
	}
	if input.Action == "suspendre" {
		var auteur models.User
		if database.DB.First(&auteur, message.AuteurID).Error != nil || auteur.Role == "admin" || auteur.ID == user.ID {
			c.JSON(403, gin.H{"error": "Suspension non autorisée"})
			return
		}
	}
	statut := "traite"
	if input.Action == "analyse" {
		statut = "analyse"
	}
	if input.Action == "valider" {
		statut = "valide"
	}
	if input.Action == "rejeter" {
		statut = "rejete"
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if input.Action == "supprimer" {
			if err := tx.Delete(&message).Error; err != nil {
				return err
			}
		}
		if input.Action == "suspendre" {
			fin := time.Now().Add(time.Duration(input.Jours) * 24 * time.Hour).Format(time.RFC3339)
			if err := tx.Model(&models.User{}).Where("id = ?", message.AuteurID).Updates(map[string]interface{}{"statut_compte": "suspendu", "date_fin_suspension": fin}).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&signalement).Updates(map[string]interface{}{"statut": statut, "decision": input.Motif}).Error; err != nil {
			return err
		}
		return tx.Create(&models.ForumModeration{ModerateurID: user.ID, MessageID: message.ID, SujetID: message.SujetID, Action: input.Action, Motif: input.Motif}).Error
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de traiter le signalement"})
		return
	}
	if input.Action != "analyse" && input.Action != "valider" {
		notifier(message.AuteurID, "moderation:"+c.Param("id"), "Une décision de modération concerne votre message : "+input.Action+". "+strings.TrimSpace(input.Motif))
	}
	c.Status(http.StatusNoContent)
}

func VerrouillerSujetForum(c *gin.Context) {
	if !moderateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	var input struct {
		Verrouille bool `json:"verrouille"`
	}
	if c.ShouldBindJSON(&input) != nil {
		c.JSON(400, gin.H{"error": "Données invalides"})
		return
	}
	var sujet models.ForumSujet
	if database.DB.First(&sujet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Discussion introuvable"})
		return
	}
	action := "deverrouillage"
	if input.Verrouille {
		action = "verrouillage"
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&sujet).Update("verrouille", input.Verrouille).Error; err != nil {
			return err
		}
		return tx.Create(&models.ForumModeration{ModerateurID: user.ID, SujetID: sujet.ID, Action: action}).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier la discussion"})
		return
	}
	c.JSON(200, sujet)
}
