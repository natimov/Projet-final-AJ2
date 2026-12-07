package handlers

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"meridian/back/api/database"
	"meridian/back/api/models"
)

type annonceInput struct {
	Titre           string   `json:"title"`
	Description     string   `json:"description"`
	Categorie       string   `json:"category"`
	ProjetPotentiel string   `json:"project_idea"`
	Etat            string   `json:"condition"`
	Lieu            string   `json:"location"`
	Type            string   `json:"type"`
	Prix            float64  `json:"price"`
	Photos          []string `json:"photos"`
	Statut          string   `json:"status"`
}

type annoncePublique struct {
	ID              uint     `json:"ID"`
	Titre           string   `json:"title"`
	Description     string   `json:"description"`
	Categorie       string   `json:"category"`
	ProjetPotentiel string   `json:"project_idea"`
	Etat            string   `json:"condition"`
	Lieu            string   `json:"location"`
	Type            string   `json:"type"`
	Prix            float64  `json:"price"`
	Photos          []string `json:"photos"`
	Statut          string   `json:"status"`
	Auteur          string   `json:"author"`
}

func jsonPhotos(photos []string) (string, error) {
	data, err := json.Marshal(photos)
	return string(data), err
}

func photoValide(photo string) bool {
	parties := strings.SplitN(photo, ",", 2)
	if len(parties) != 2 {
		return false
	}

	formats := []string{"data:image/jpeg;base64", "data:image/png;base64", "data:image/webp;base64"}
	if !contient(formats, parties[0]) || len(parties[1]) > 550000 {
		return false
	}

	image, err := base64.StdEncoding.DecodeString(parties[1])
	if err != nil || len(image) > 400*1024 {
		return false
	}
	return "data:"+http.DetectContentType(image)+";base64" == parties[0]
}

func lireAnnonce(c *gin.Context) (annonceInput, bool) {
	var donnees annonceInput
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2*1024*1024)
	if err := c.ShouldBindJSON(&donnees); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return donnees, false
	}
	donnees.Titre = strings.TrimSpace(donnees.Titre)
	donnees.Description = strings.TrimSpace(donnees.Description)
	donnees.Lieu = strings.TrimSpace(donnees.Lieu)
	donnees.ProjetPotentiel = strings.TrimSpace(donnees.ProjetPotentiel)
	if donnees.Titre == "" || utf8.RuneCountInString(donnees.Titre) > 100 ||
		donnees.Description == "" || utf8.RuneCountInString(donnees.Description) > 1000 ||
		donnees.Lieu == "" || utf8.RuneCountInString(donnees.Lieu) > 120 ||
		utf8.RuneCountInString(donnees.ProjetPotentiel) > 120 ||
		!contient([]string{"wood", "metal", "textile", "plastic", "other"}, donnees.Categorie) ||
		!contient([]string{"good", "used", "repair"}, donnees.Etat) ||
		!contient([]string{"donation", "sale"}, donnees.Type) ||
		!contient([]string{"draft", "pending"}, donnees.Statut) ||
		donnees.Prix < 0 || donnees.Prix > 99999 ||
		(donnees.Type == "sale" && donnees.Prix < 0.01) ||
		len(donnees.Photos) > 3 || (donnees.Statut == "pending" && len(donnees.Photos) == 0) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Informations de l'annonce invalides"})
		return donnees, false
	}
	for _, photo := range donnees.Photos {
		if !photoValide(photo) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Photo invalide"})
			return donnees, false
		}
	}
	if donnees.Type == "donation" {
		donnees.Prix = 0
	}
	if donnees.Photos == nil {
		donnees.Photos = []string{}
	}
	return donnees, true
}

func contient(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func nomsAuteurs(annonces []models.Annonce) (map[uint]string, error) {
	noms := map[uint]string{}
	ids := make([]uint, 0, len(annonces))
	for _, annonce := range annonces {
		ids = append(ids, annonce.UtilisateurID)
	}
	if len(ids) == 0 {
		return noms, nil
	}

	var utilisateurs []models.User
	err := database.DB.Select("id", "nom", "prenom").Where("id IN ?", ids).Find(&utilisateurs).Error
	if err != nil {
		return nil, err
	}
	for _, utilisateur := range utilisateurs {
		noms[utilisateur.ID] = strings.TrimSpace(utilisateur.Prenom + " " + utilisateur.Nom)
	}
	return noms, nil
}

func annonceID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Annonce introuvable"})
		return 0, false
	}
	return id, true
}

func GetMesAnnonces(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	annonces := []models.Annonce{}
	if err := database.DB.Where("utilisateur_id = ?", utilisateur.ID).Order("created_at desc").Find(&annonces).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les annonces"})
		return
	}
	c.JSON(http.StatusOK, annonces)
}

func GetAnnoncesPubliees(c *gin.Context) {
	annonces := []models.Annonce{}
	if err := database.DB.Select("id", "utilisateur_id", "titre", "description", "categorie", "projet_potentiel", "etat", "lieu", "type", "prix", "photos", "statut").Where("statut = ?", "approved").Order("created_at desc").Find(&annonces).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les annonces"})
		return
	}

	noms, err := nomsAuteurs(annonces)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les annonces"})
		return
	}
	resultat := make([]annoncePublique, 0, len(annonces))
	for _, annonce := range annonces {
		resultat = append(resultat, annoncePublique{
			ID: annonce.ID, Titre: annonce.Titre, Description: annonce.Description,
			Categorie: annonce.Categorie, ProjetPotentiel: annonce.ProjetPotentiel,
			Etat: annonce.Etat, Lieu: annonce.Lieu, Type: annonce.Type,
			Prix: annonce.Prix, Photos: annonce.Photos, Statut: annonce.Statut,
			Auteur: noms[annonce.UtilisateurID],
		})
	}
	c.JSON(http.StatusOK, resultat)
}

func CreateAnnonce(c *gin.Context) {
	utilisateur := c.MustGet("user").(models.User)
	if utilisateur.Role != "particulier" && utilisateur.Role != "professionnel" && utilisateur.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux particuliers et professionnels"})
		return
	}
	donnees, ok := lireAnnonce(c)
	if !ok {
		return
	}
	annonce := models.Annonce{
		UtilisateurID:   utilisateur.ID,
		Titre:           donnees.Titre,
		Description:     donnees.Description,
		Categorie:       donnees.Categorie,
		ProjetPotentiel: donnees.ProjetPotentiel,
		Etat:            donnees.Etat,
		Lieu:            donnees.Lieu,
		Type:            donnees.Type,
		Prix:            donnees.Prix,
		Photos:          donnees.Photos,
		Statut:          donnees.Statut,
	}
	if err := database.DB.Create(&annonce).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de créer l'annonce"})
		return
	}
	c.JSON(http.StatusCreated, annonce)
}

func UpdateAnnonce(c *gin.Context) {
	id, ok := annonceID(c)
	if !ok {
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	donnees, ok := lireAnnonce(c)
	if !ok {
		return
	}
	photoJSON, err := jsonPhotos(donnees.Photos)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Photos invalides"})
		return
	}
	modifications := map[string]interface{}{
		"titre":            donnees.Titre,
		"description":      donnees.Description,
		"categorie":        donnees.Categorie,
		"projet_potentiel": donnees.ProjetPotentiel,
		"etat":             donnees.Etat,
		"lieu":             donnees.Lieu,
		"type":             donnees.Type,
		"prix":             donnees.Prix,
		"photos":           photoJSON,
		"statut":           donnees.Statut,
		"motif":            "",
		"notification":     false,
	}
	statutsModifiables := []string{"draft", "pending", "approved", "refused", "changes_requested"}
	resultat := database.DB.Model(&models.Annonce{}).
		Where("id = ? AND utilisateur_id = ? AND statut IN ?", id, utilisateur.ID, statutsModifiables).
		Updates(modifications)
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier l'annonce"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Annonce introuvable ou non modifiable"})
		return
	}
	var annonce models.Annonce
	if err := database.DB.Where("utilisateur_id = ?", utilisateur.ID).First(&annonce, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger l'annonce"})
		return
	}
	c.JSON(http.StatusOK, annonce)
}

func DeleteAnnonce(c *gin.Context) {
	id, ok := annonceID(c)
	if !ok {
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	resultat := database.DB.Where("id = ? AND utilisateur_id = ? AND statut NOT IN ?", id, utilisateur.ID, []string{"sold", "archived", "reserved"}).Delete(&models.Annonce{})
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de supprimer l'annonce"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Annonce introuvable ou non supprimable"})
		return
	}
	c.Status(http.StatusNoContent)
}

func ReadAnnonceNotification(c *gin.Context) {
	id, ok := annonceID(c)
	if !ok {
		return
	}
	utilisateur := c.MustGet("user").(models.User)
	resultat := database.DB.Model(&models.Annonce{}).Where("id = ? AND utilisateur_id = ?", id, utilisateur.ID).Update("notification", false)
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de modifier la notification"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Annonce introuvable"})
		return
	}
	c.Status(http.StatusNoContent)
}

func GetAdminAnnonces(c *gin.Context) {
	annonces := []models.Annonce{}
	if err := database.DB.Where("statut <> ?", "draft").Order("created_at desc").Find(&annonces).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les annonces"})
		return
	}
	noms, err := nomsAuteurs(annonces)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les annonces"})
		return
	}
	for i := range annonces {
		annonces[i].Auteur = noms[annonces[i].UtilisateurID]
	}
	c.JSON(http.StatusOK, annonces)
}

func DecideAnnonce(c *gin.Context) {
	id, ok := annonceID(c)
	if !ok {
		return
	}
	var donnees struct {
		Statut string `json:"status"`
		Motif  string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&donnees); err != nil ||
		!contient([]string{"approved", "refused", "changes_requested", "sold", "archived"}, donnees.Statut) ||
		utf8.RuneCountInString(donnees.Motif) > 500 ||
		((donnees.Statut == "refused" || donnees.Statut == "changes_requested") && strings.TrimSpace(donnees.Motif) == "") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Décision invalide"})
		return
	}
	statutsAutorises := []string{"pending"}
	if donnees.Statut == "sold" {
		statutsAutorises = []string{"approved"}
	}
	if donnees.Statut == "archived" {
		statutsAutorises = []string{"approved", "sold", "refused"}
	}
	modifications := map[string]interface{}{
		"statut":       donnees.Statut,
		"motif":        strings.TrimSpace(donnees.Motif),
		"notification": true,
	}
	requete := database.DB.Model(&models.Annonce{}).Where("id = ? AND statut IN ?", id, statutsAutorises)
	if donnees.Statut == "sold" {
		requete = requete.Where("type = ?", "sale")
		modifications["vendu_le"] = time.Now()
	}
	resultat := requete.Updates(modifications)
	if resultat.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de traiter l'annonce"})
		return
	}
	if resultat.RowsAffected == 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Annonce introuvable ou décision impossible"})
		return
	}
	c.Status(http.StatusNoContent)
}
