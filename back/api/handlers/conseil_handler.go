package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func GetConseils(c *gin.Context) {
	conseils := []models.Conseil{}
	if err := database.DB.Where("statut = ?", "published").Order("created_at desc").Find(&conseils).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les conseils"})
		return
	}
	c.JSON(http.StatusOK, conseils)
}

func GetMesConseils(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	conseils := []models.Conseil{}
	if err := database.DB.Where("auteur_id = ?", utilisateur.ID).Order("created_at desc").Find(&conseils).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les conseils"})
		return
	}
	c.JSON(http.StatusOK, conseils)
}

func EnregistrerConseil(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "admin" && !utilisateur.EstAnimateurFormateur {
		c.JSON(http.StatusForbidden, gin.H{"error": "Publication réservée aux animateurs et formateurs"})
		return
	}
	var donnees struct {
		Titre     string `json:"title"`
		Contenu   string `json:"content"`
		Categorie string `json:"category"`
		MotsCles  string `json:"keywords"`
		Image     string `json:"image"`
		Statut    string `json:"status"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
	if err := c.ShouldBindJSON(&donnees); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}
	donnees.Titre = strings.TrimSpace(donnees.Titre)
	donnees.Contenu = strings.TrimSpace(donnees.Contenu)
	donnees.MotsCles = strings.TrimSpace(donnees.MotsCles)
	if c.Request.Method == http.MethodPut && donnees.Statut == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Statut manquant"})
		return
	}
	if donnees.Statut == "" {
		donnees.Statut = "published"
	}
	if donnees.Titre == "" || utf8.RuneCountInString(donnees.Titre) > 120 ||
		donnees.Contenu == "" || utf8.RuneCountInString(donnees.Contenu) > 20000 ||
		utf8.RuneCountInString(donnees.MotsCles) > 200 ||
		!contient([]string{"draft", "published"}, donnees.Statut) ||
		!contient([]string{"wood", "metal", "textile", "plastic", "decoration", "repair", "tutorials", "tips", "news"}, donnees.Categorie) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Conseil invalide"})
		return
	}
	if donnees.Image != "" && !photoValide(donnees.Image) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image invalide"})
		return
	}
	conseil := models.Conseil{
		Titre:     donnees.Titre,
		Contenu:   donnees.Contenu,
		Categorie: donnees.Categorie,
		MotsCles:  donnees.MotsCles,
		Image:     donnees.Image,
		AuteurID:  utilisateur.ID,
		Auteur:    strings.TrimSpace(utilisateur.Prenom + " " + utilisateur.Nom),
		Statut:    donnees.Statut,
	}
	if c.Request.Method == http.MethodPut {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Conseil introuvable"})
			return
		}
		modifications := map[string]interface{}{
			"titre": conseil.Titre, "contenu": conseil.Contenu, "categorie": conseil.Categorie,
			"mots_cles": conseil.MotsCles, "image": conseil.Image, "statut": conseil.Statut,
		}
		resultat := database.DB.Model(&models.Conseil{}).
			Where("id = ? AND auteur_id = ? AND statut = ?", id, utilisateur.ID, "draft").
			Updates(modifications)
		if resultat.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier le conseil"})
			return
		}
		if resultat.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Brouillon introuvable"})
			return
		}
		if err := database.DB.Where("auteur_id = ?", utilisateur.ID).First(&conseil, id).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger le conseil"})
			return
		}
		c.JSON(http.StatusOK, conseil)
		return
	}
	if err := database.DB.Create(&conseil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible d'enregistrer le conseil"})
		return
	}
	c.JSON(http.StatusCreated, conseil)
}

func SupprimerBrouillonConseil(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "admin" && !utilisateur.EstAnimateurFormateur {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux animateurs et formateurs"})
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Brouillon introuvable"})
		return
	}
	resultat := database.DB.Where("id = ? AND auteur_id = ? AND statut = ?", id, utilisateur.ID, "draft").Delete(&models.Conseil{})
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer le brouillon"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Brouillon introuvable"})
		return
	}
	c.Status(http.StatusNoContent)
}

func GetFavorisConseils(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	ids := []uint{}
	if err := database.DB.Model(&models.FavoriConseil{}).Where("utilisateur_id = ?", utilisateur.ID).Pluck("conseil_id", &ids).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les favoris"})
		return
	}
	c.JSON(http.StatusOK, ids)
}

func ModifierFavoriConseil(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Conseil introuvable"})
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	if c.Request.Method == http.MethodDelete {
		err = database.DB.Where("utilisateur_id = ? AND conseil_id = ?", utilisateur.ID, id).Delete(&models.FavoriConseil{}).Error
	} else {
		var conseil models.Conseil
		if err = database.DB.Where("statut = ?", "published").First(&conseil, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Conseil introuvable"})
			return
		}
		favori := models.FavoriConseil{UtilisateurID: utilisateur.ID, ConseilID: uint(id)}
		err = database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&favori).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier les favoris"})
		return
	}
	c.Status(http.StatusNoContent)
}
