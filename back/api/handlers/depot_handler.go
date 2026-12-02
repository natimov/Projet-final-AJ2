package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

type depotInput struct {
	Description string   `json:"description"`
	Categorie   string   `json:"category"`
	Lieu        string   `json:"location"`
	Dimensions  string   `json:"dimensions"`
	Poids       float64  `json:"weight"`
	Photos      []string `json:"photos"`
	Statut      string   `json:"status"`
}

func lireDepot(c *gin.Context) (depotInput, bool) {
	var donnees depotInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2*1024*1024)
	if err := c.ShouldBindJSON(&donnees); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return donnees, false
	}
	donnees.Description = strings.TrimSpace(donnees.Description)
	donnees.Lieu = strings.TrimSpace(donnees.Lieu)
	donnees.Dimensions = strings.TrimSpace(donnees.Dimensions)
	if donnees.Description == "" || utf8.RuneCountInString(donnees.Description) > 1000 ||
		donnees.Lieu == "" || utf8.RuneCountInString(donnees.Lieu) > 120 ||
		donnees.Dimensions == "" || utf8.RuneCountInString(donnees.Dimensions) > 80 ||
		donnees.Poids <= 0 || donnees.Poids > 10000 ||
		!contient([]string{"wood", "metal", "textile", "plastic", "other"}, donnees.Categorie) ||
		!contient([]string{"draft", "pending"}, donnees.Statut) || len(donnees.Photos) > 3 ||
		(donnees.Statut == "pending" && len(donnees.Photos) == 0) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Informations du dépôt invalides"})
		return donnees, false
	}
	for _, photo := range donnees.Photos {
		if !photoValide(photo) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Photo invalide"})
			return donnees, false
		}
	}
	if donnees.Photos == nil {
		donnees.Photos = []string{}
	}
	return donnees, true
}

func depotID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dépôt introuvable"})
		return 0, false
	}
	return id, true
}

func GetMesDepots(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	depots := []models.Depot{}
	if err := database.DB.Where("utilisateur_id = ?", utilisateur.ID).Order("created_at desc").Find(&depots).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les dépôts"})
		return
	}
	c.JSON(http.StatusOK, depots)
}

func CreateDepot(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "particulier" && utilisateur.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux particuliers"})
		return
	}
	donnees, ok := lireDepot(c)
	if !ok {
		return
	}
	depot := models.Depot{
		UtilisateurID: utilisateur.ID,
		Description:   donnees.Description,
		Categorie:     donnees.Categorie,
		Lieu:          donnees.Lieu,
		Dimensions:    donnees.Dimensions,
		Poids:         donnees.Poids,
		Photos:        donnees.Photos,
		Statut:        donnees.Statut,
	}
	if err := database.DB.Create(&depot).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer le dépôt"})
		return
	}
	c.JSON(http.StatusCreated, depot)
}

func UpdateDepot(c *gin.Context) {
	id, ok := depotID(c)
	if !ok {
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	donnees, ok := lireDepot(c)
	if !ok {
		return
	}
	photos, err := jsonPhotos(donnees.Photos)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Photos invalides"})
		return
	}
	modifications := map[string]interface{}{
		"description":  donnees.Description,
		"categorie":    donnees.Categorie,
		"lieu":         donnees.Lieu,
		"dimensions":   donnees.Dimensions,
		"poids":        donnees.Poids,
		"photos":       photos,
		"statut":       donnees.Statut,
		"motif":        "",
		"notification": false,
	}
	statutsModifiables := []string{"draft", "pending", "refused"}
	resultat := database.DB.Model(&models.Depot{}).
		Where("id = ? AND utilisateur_id = ? AND statut IN ?", id, utilisateur.ID, statutsModifiables).
		Updates(modifications)
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier le dépôt"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dépôt introuvable ou non modifiable"})
		return
	}
	var depot models.Depot
	if err := database.DB.Where("utilisateur_id = ?", utilisateur.ID).First(&depot, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger le dépôt"})
		return
	}
	c.JSON(http.StatusOK, depot)
}

func DeleteDepot(c *gin.Context) {
	id, ok := depotID(c)
	if !ok {
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	resultat := database.DB.Where("id = ? AND utilisateur_id = ? AND statut IN ?", id, utilisateur.ID, []string{"draft", "pending", "refused"}).Delete(&models.Depot{})
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer le dépôt"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dépôt introuvable ou non supprimable"})
		return
	}
	c.Status(http.StatusNoContent)
}

func ReadDepotNotification(c *gin.Context) {
	id, ok := depotID(c)
	if !ok {
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	resultat := database.DB.Model(&models.Depot{}).Where("id = ? AND utilisateur_id = ?", id, utilisateur.ID).Update("notification", false)
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier la notification"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Dépôt introuvable"})
		return
	}
	c.Status(http.StatusNoContent)
}

func GetCheckDepots(c *gin.Context) {
	depots := []models.Depot{}
	if err := database.DB.Where("statut <> ?", "draft").Order("created_at desc").Find(&depots).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les dépôts"})
		return
	}
	c.JSON(http.StatusOK, depots)
}

func DecideDepot(c *gin.Context) {
	id, ok := depotID(c)
	if !ok {
		return
	}
	var donnees struct {
		Statut     string `json:"status"`
		Motif      string `json:"reason"`
		Conteneur  string `json:"container"`
		Code       string `json:"code"`
		CodeBarre  string `json:"barcode"`
		DateLimite string `json:"deadline"`
	}
	if err := c.ShouldBindJSON(&donnees); err != nil || !contient([]string{"approved", "refused"}, donnees.Statut) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Décision invalide"})
		return
	}
	donnees.Motif = strings.TrimSpace(donnees.Motif)
	donnees.Conteneur = strings.TrimSpace(donnees.Conteneur)
	donnees.Code = strings.TrimSpace(donnees.Code)
	donnees.CodeBarre = strings.TrimSpace(donnees.CodeBarre)
	if len(donnees.Motif) > 500 ||
		len(donnees.Conteneur) > 160 ||
		len(donnees.Code) > 100 ||
		len(donnees.CodeBarre) > 100 ||
		(donnees.Statut == "refused" && donnees.Motif == "") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Informations invalides"})
		return
	}
	if donnees.Statut == "approved" {
		dateLimite, err := time.Parse("2006-01-02", donnees.DateLimite)
		aujourdhui := time.Now().UTC().Truncate(24 * time.Hour)
		if err != nil || dateLimite.Before(aujourdhui) ||
			donnees.Conteneur == "" || donnees.Code == "" || donnees.CodeBarre == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Informations du conteneur invalides"})
			return
		}
	} else {
		donnees.Conteneur = ""
		donnees.Code = ""
		donnees.CodeBarre = ""
		donnees.DateLimite = ""
	}
	modifications := map[string]interface{}{
		"statut":       donnees.Statut,
		"motif":        donnees.Motif,
		"conteneur":    donnees.Conteneur,
		"code":         donnees.Code,
		"code_barre":   donnees.CodeBarre,
		"date_limite":  donnees.DateLimite,
		"notification": true,
	}
	resultat := database.DB.Model(&models.Depot{}).
		Where("id = ? AND statut = ?", id, "pending").
		Updates(modifications)
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de traiter le dépôt"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Dépôt introuvable ou décision impossible"})
		return
	}
	c.Status(http.StatusNoContent)
}

func ConfirmerRecuperation(c *gin.Context) {
	id, ok := depotID(c)
	if !ok {
		return
	}
	resultat := database.DB.Model(&models.Depot{}).
		Where("id = ? AND statut = ?", id, "approved").
		Updates(map[string]interface{}{"statut": "recovered", "notification": true})
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de confirmer la récupération"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Récupération impossible"})
		return
	}
	c.Status(http.StatusNoContent)
}
