package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func publierConseilsPrevus() error {
	return database.DB.Model(&models.Conseil{}).Where("statut = ? AND date_publication <= ?", "scheduled", time.Now()).Update("statut", "published").Error
}

func GetConseils(c *gin.Context) {
	if publierConseilsPrevus() != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les conseils"})
		return
	}
	conseils := []models.Conseil{}
	if err := database.DB.Where("statut = ?", "published").Order("created_at desc").Find(&conseils).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les conseils"})
		return
	}
	c.JSON(http.StatusOK, conseils)
}

func GetMesConseils(c *gin.Context) {
	if publierConseilsPrevus() != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les conseils"})
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "admin" && utilisateur.Role != "salarie" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux salariés"})
		return
	}
	conseils := []models.Conseil{}
	if err := database.DB.Order("created_at desc").Find(&conseils).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les conseils"})
		return
	}
	c.JSON(http.StatusOK, conseils)
}

func EnregistrerConseil(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "admin" && utilisateur.Role != "salarie" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Publication réservée aux animateurs et formateurs"})
		return
	}
	var donnees struct {
		Titre           string     `json:"title"`
		Contenu         string     `json:"content"`
		Categorie       string     `json:"category"`
		MotsCles        string     `json:"keywords"`
		Image           string     `json:"image"`
		Images          []string   `json:"images"`
		Statut          string     `json:"status"`
		DatePublication *time.Time `json:"published_at"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 3*1024*1024)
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
		!contient([]string{"draft", "published", "scheduled"}, donnees.Statut) ||
		!contient([]string{"wood", "metal", "textile", "plastic", "decoration", "repair", "tutorials", "tips", "news"}, donnees.Categorie) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Conseil invalide"})
		return
	}
	if donnees.Images == nil && donnees.Image != "" {
		donnees.Images = []string{donnees.Image}
	}
	if len(donnees.Images) > 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Trois images maximum"})
		return
	}
	for _, image := range donnees.Images {
		if !photoValide(image) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Image invalide"})
			return
		}
	}
	if donnees.Image != "" && !photoValide(donnees.Image) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image invalide"})
		return
	}
	if donnees.Statut == "scheduled" && (donnees.DatePublication == nil || !donnees.DatePublication.After(time.Now())) {
		c.JSON(400, gin.H{"error": "La date de publication doit être à venir"})
		return
	}
	var existant models.Conseil
	if c.Request.Method == http.MethodPut {
		query := database.DB.Where("id = ? AND statut IN ?", c.Param("id"), []string{"draft", "published", "scheduled", "archived"})
		if query.First(&existant).Error != nil {
			c.JSON(404, gin.H{"error": "Conseil introuvable"})
			return
		}
	}
	if donnees.Statut == "published" {
		if existant.Statut == "published" && existant.DatePublication != nil {
			donnees.DatePublication = existant.DatePublication
		} else {
			maintenant := time.Now()
			donnees.DatePublication = &maintenant
		}
	} else if donnees.Statut == "draft" {
		donnees.DatePublication = nil
	}
	conseil := models.Conseil{
		Titre:           donnees.Titre,
		Contenu:         donnees.Contenu,
		Categorie:       donnees.Categorie,
		MotsCles:        donnees.MotsCles,
		Image:           donnees.Image,
		Images:          donnees.Images,
		AuteurID:        utilisateur.ID,
		Auteur:          strings.TrimSpace(utilisateur.Prenom + " " + utilisateur.Nom),
		Statut:          donnees.Statut,
		DatePublication: donnees.DatePublication,
	}
	if c.Request.Method == http.MethodPut {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil || id == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Conseil introuvable"})
			return
		}
		images, err := json.Marshal(conseil.Images)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Images invalides"})
			return
		}
		modifications := map[string]interface{}{
			"titre": conseil.Titre, "contenu": conseil.Contenu, "categorie": conseil.Categorie,
			"mots_cles": conseil.MotsCles, "image": conseil.Image, "images": string(images), "statut": conseil.Statut, "date_publication": conseil.DatePublication,
		}
		resultat := database.DB.Model(&models.Conseil{}).
			Where("id = ? AND auteur_id = ? AND statut IN ?", id, existant.AuteurID, []string{"draft", "published", "scheduled", "archived"}).
			Updates(modifications)
		if resultat.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier le conseil"})
			return
		}
		if resultat.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Brouillon introuvable"})
			return
		}
		if err := database.DB.Where("auteur_id = ?", existant.AuteurID).First(&conseil, id).Error; err != nil {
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
	if utilisateur.Role != "admin" && utilisateur.Role != "salarie" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux animateurs et formateurs"})
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Brouillon introuvable"})
		return
	}
	query := database.DB.Where("id = ? AND statut = ?", id, "draft")
	resultat := query.Delete(&models.Conseil{})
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

func ArchiverConseil(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "admin" && utilisateur.Role != "salarie" {
		c.JSON(403, gin.H{"error": "Accès réservé aux animateurs et formateurs"})
		return
	}
	query := database.DB.Model(&models.Conseil{}).Where("id = ? AND statut IN ?", c.Param("id"), []string{"published", "scheduled"})
	result := query.Update("statut", "archived")
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'archiver le conseil"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Conseil introuvable"})
		return
	}
	c.Status(204)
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
