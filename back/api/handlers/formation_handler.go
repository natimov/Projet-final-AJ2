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

func formateur(c *gin.Context) bool {
	user := c.MustGet("user").(models.User)
	if user.Role == "admin" || user.Role == "salarie" {
		return true
	}
	c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux animateurs et formateurs"})
	return false
}

func responsable(c *gin.Context) bool {
	user := c.MustGet("user").(models.User)
	if user.Role == "admin" || user.Role == "salarie" {
		return true
	}
	c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux responsables de validation"})
	return false
}

func GetMesFormations(c *gin.Context) {
	if !formateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	formations := []models.Prestation{}
	if err := database.DB.Where("animateur_id = ?", user.ID).Order("created_at desc").Find(&formations).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les formations"})
		return
	}
	c.JSON(200, formations)
}

func EnregistrerFormation(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	if !formateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	var f models.Prestation
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
	if c.ShouldBindJSON(&f) != nil {
		c.JSON(400, gin.H{"error": "Données invalides"})
		return
	}
	f.Nom = strings.TrimSpace(f.Nom)
	f.Description = strings.TrimSpace(f.Description)
	f.Objectifs = strings.TrimSpace(f.Objectifs)
	f.Lieu = strings.TrimSpace(f.Lieu)
	date, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
	if err != nil || !date.After(time.Now()) ||
		f.Nom == "" || len(f.Nom) > 240 || f.Description == "" ||
		f.Objectifs == "" || f.Lieu == "" || f.Theme == "" ||
		f.Duree < 1 || f.NombrePlaces < 1 || f.Prix < 0 ||
		!contient([]string{"training", "workshop", "event"}, f.Type) ||
		!contient([]string{"beginner", "intermediate", "expert"}, f.Niveau) ||
		!contient([]string{"draft", "pending"}, f.Statut) ||
		(f.ImageIllustration != "" && !photoValide(f.ImageIllustration)) {
		c.JSON(400, gin.H{"error": "Vérifiez les informations de la formation et sa date"})
		return
	}
	if c.Request.Method == http.MethodPost {
		f.Model = gorm.Model{}
		f.AnimateurID = user.ID
		f.CategorieID = 0
		f.MotifRefus = ""
		if err := database.DB.Omit("Categorie").Create(&f).Error; err != nil {
			c.JSON(500, gin.H{"error": "Impossible d'enregistrer la formation"})
			return
		}
		if f.Statut == "pending" {
			notifierResponsables(f)
		}
		c.JSON(201, f)
		return
	}
	var ancienne models.Prestation
	if database.DB.Where("id = ? AND animateur_id = ?", c.Param("id"), user.ID).First(&ancienne).Error != nil {
		c.JSON(404, gin.H{"error": "Formation introuvable"})
		return
	}
	if ancienne.Statut == "published" && f.Statut != "pending" {
		c.JSON(400, gin.H{"error": "La modification doit être renvoyée pour validation"})
		return
	}
	var nombre int64
	if err := database.DB.Model(&models.Reservation{}).Where("type_activite = ? AND activite_id = ? AND statut IN ?", "offering", ancienne.ID, []string{"confirmed", "waiting"}).Count(&nombre).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de vérifier les inscriptions"})
		return
	}
	if nombre != 0 && (ancienne.Date != f.Date || ancienne.Duree != f.Duree || ancienne.NombrePlaces != f.NombrePlaces || ancienne.Prix != f.Prix || ancienne.Lieu != f.Lieu || ancienne.Type != f.Type) {
		c.JSON(409, gin.H{"error": "Le type, la date, la durée, le lieu, le prix et les places ne peuvent pas changer lorsqu'il y a des inscriptions"})
		return
	}
	changes := map[string]interface{}{
		"nom":                f.Nom,
		"description":        f.Description,
		"type":               f.Type,
		"theme":              f.Theme,
		"objectifs":          f.Objectifs,
		"niveau":             f.Niveau,
		"date":               f.Date,
		"duree":              f.Duree,
		"nombre_places":      f.NombrePlaces,
		"lieu":               f.Lieu,
		"prix":               f.Prix,
		"image_illustration": f.ImageIllustration,
		"statut":             f.Statut,
		"motif_refus":        "",
	}
	result := database.DB.Model(&models.Prestation{}).Where("id = ? AND animateur_id = ? AND statut IN ?", c.Param("id"), user.ID, []string{"draft", "refused", "published"}).Updates(changes)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'enregistrer la formation"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Formation introuvable ou non modifiable"})
		return
	}
	if f.Statut == "pending" {
		ancienne.Nom = f.Nom
		notifierResponsables(ancienne)
	}
	c.Status(204)
}

func notifierResponsables(formation models.Prestation) {
	var users []models.User
	if database.DB.Where("role IN ?", []string{"admin", "salarie"}).Find(&users).Error != nil {
		return
	}
	for _, user := range users {
		notifier(user.ID, "validation:"+strconv.Itoa(int(formation.ID))+":"+time.Now().Format(time.RFC3339Nano), "Une activité attend votre validation : "+formation.Nom)
	}
}

func SupprimerFormation(c *gin.Context) {
	if !formateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	result := database.DB.Where("id = ? AND animateur_id = ? AND statut = ?", c.Param("id"), user.ID, "draft").Delete(&models.Prestation{})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de supprimer le brouillon"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Brouillon introuvable"})
		return
	}
	c.Status(204)
}

func ChangerStatutFormation(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	if !formateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	var f models.Prestation
	if database.DB.Where("animateur_id = ?", user.ID).First(&f, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Formation introuvable"})
		return
	}
	action := c.Param("action")
	if action == "cloturer" {
		date, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
		if f.Statut != "published" || err != nil || date.Add(time.Duration(f.Duree)*time.Minute).After(time.Now()) {
			c.JSON(400, gin.H{"error": "La formation doit être terminée avant sa clôture"})
			return
		}
		err = database.DB.Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&models.Prestation{}).Where("id = ? AND statut = ?", f.ID, "published").Update("statut", "completed")
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
			return tx.Model(&models.Reservation{}).Where("type_activite = ? AND activite_id = ? AND statut = ?", "offering", f.ID, "waiting").Update("statut", "cancelled").Error
		})
		if err != nil {
			c.JSON(500, gin.H{"error": "Impossible de clôturer la formation"})
			return
		}
		c.Status(204)
		return
	}
	if action != "annuler" || !contient([]string{"pending", "refused", "published"}, f.Statut) {
		c.JSON(400, gin.H{"error": "Cette formation ne peut pas être annulée"})
		return
	}
	if f.Statut == "published" {
		debut, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
		if err != nil || !debut.After(time.Now()) {
			c.JSON(400, gin.H{"error": "Une formation commencée ne peut plus être annulée"})
			return
		}
	}
	var inscrits []models.Reservation
	if err := database.DB.Where("type_activite = ? AND activite_id = ? AND statut IN ?", "offering", f.ID, []string{"confirmed", "waiting"}).Find(&inscrits).Error; err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les inscriptions"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Prestation{}).Where("id = ? AND statut = ?", f.ID, f.Statut).Update("statut", "cancelled")
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		for _, inscription := range inscrits {
			if err := rembourserReservation(tx, inscription); err != nil {
				return err
			}
		}
		return tx.Model(&models.Reservation{}).Where("type_activite = ? AND activite_id = ? AND statut IN ?", "offering", f.ID, []string{"confirmed", "waiting"}).Updates(map[string]interface{}{"statut": "cancelled"}).Error
	})
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible d'annuler la formation"})
		return
	}
	for _, inscription := range inscrits {
		notifier(inscription.UtilisateurID, "annulation:"+c.Param("id"), "L'activité « "+f.Nom+" » a été annulée.")
	}
	c.Status(204)
}

func InscriptionsFormation(c *gin.Context) {
	if !formateur(c) {
		return
	}
	user := c.MustGet("user").(models.User)
	var f models.Prestation
	if database.DB.Where("animateur_id = ?", user.ID).First(&f, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Formation introuvable"})
		return
	}
	var reservations []models.Reservation
	if database.DB.Where("type_activite = ? AND activite_id = ? AND statut IN ?", "offering", f.ID, []string{"confirmed", "waiting"}).Order("updated_at asc").Find(&reservations).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les inscriptions"})
		return
	}
	inscrits := []gin.H{}
	attente := []gin.H{}
	for _, r := range reservations {
		var u models.User
		if database.DB.First(&u, r.UtilisateurID).Error != nil {
			c.JSON(500, gin.H{"error": "Impossible de charger les inscriptions"})
			return
		}
		personne := gin.H{"id": r.ID, "nom": u.Nom, "prenom": u.Prenom}
		if r.Statut == "confirmed" {
			inscrits = append(inscrits, personne)
		} else {
			attente = append(attente, personne)
		}
	}
	c.JSON(200, gin.H{"inscrits": inscrits, "attente": attente, "places_restantes": max(0, f.NombrePlaces-len(inscrits))})
}

func GetFormationsAValider(c *gin.Context) {
	if !responsable(c) {
		return
	}
	formations := []models.Prestation{}
	if database.DB.Where("statut = ? AND animateur_id > 0", "pending").Order("created_at asc").Find(&formations).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les formations"})
		return
	}
	c.JSON(200, formations)
}

func DeciderFormation(c *gin.Context) {
	activitesMutex.Lock()
	defer activitesMutex.Unlock()
	if !responsable(c) {
		return
	}
	var decision struct {
		Statut string `json:"statut"`
		Motif  string `json:"motif"`
	}
	var destinataire models.Prestation
	if database.DB.Where("statut = ? AND animateur_id > 0", "pending").First(&destinataire, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Formation en attente introuvable"})
		return
	}
	if c.ShouldBindJSON(&decision) != nil || !contient([]string{"published", "refused"}, decision.Statut) || (decision.Statut == "refused" && strings.TrimSpace(decision.Motif) == "") {
		c.JSON(400, gin.H{"error": "Décision ou motif invalide"})
		return
	}
	if decision.Statut == "published" {
		var formation models.Prestation
		if database.DB.Where("statut = ? AND animateur_id > 0", "pending").First(&formation, c.Param("id")).Error != nil {
			c.JSON(404, gin.H{"error": "Formation en attente introuvable"})
			return
		}
		debut, err := time.ParseInLocation("2006-01-02T15:04", formation.Date, time.Local)
		if err != nil || !debut.After(time.Now()) {
			c.JSON(400, gin.H{"error": "La date de la formation doit être à venir"})
			return
		}
		conflit, err := conflitPlanning(database.DB, formation.AnimateurID, debut, debut.Add(time.Duration(formation.Duree)*time.Minute), 0, formation.ID)
		if err != nil {
			c.JSON(500, gin.H{"error": "Impossible de vérifier le planning"})
			return
		}
		if conflit {
			c.JSON(409, gin.H{"error": "Cet horaire chevauche une autre activité"})
			return
		}
	}
	result := database.DB.Model(&models.Prestation{}).Where("id = ? AND statut = ? AND animateur_id > 0", c.Param("id"), "pending").Updates(map[string]interface{}{"statut": decision.Statut, "motif_refus": strings.TrimSpace(decision.Motif)})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'enregistrer la décision"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Formation en attente introuvable"})
		return
	}
	message := "Votre activité « " + destinataire.Nom + " » a été publiée."
	if decision.Statut == "refused" {
		message = "Votre activité « " + destinataire.Nom + " » a été refusée : " + strings.TrimSpace(decision.Motif)
	}
	notifier(destinataire.AnimateurID, "decision:"+c.Param("id")+":"+time.Now().Format(time.RFC3339Nano), message)
	var inscriptions []models.Reservation
	if database.DB.Where("type_activite = ? AND activite_id = ? AND statut IN ?", "offering", destinataire.ID, []string{"confirmed", "waiting"}).Find(&inscriptions).Error == nil {
		messageInscrit := "Les informations de l'activité « " + destinataire.Nom + " » ont été mises à jour."
		if decision.Statut == "refused" {
			messageInscrit = "Les modifications de l'activité « " + destinataire.Nom + " » ont été refusées par le responsable."
		}
		for _, inscription := range inscriptions {
			notifier(inscription.UtilisateurID, "decision-inscrit:"+c.Param("id")+":"+time.Now().Format(time.RFC3339Nano), messageInscrit)
		}
	}
	c.Status(204)
}
