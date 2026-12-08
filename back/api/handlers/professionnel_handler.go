package handlers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"meridian/back/api/database"
	"meridian/back/api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func professionnel(c *gin.Context) (models.User, bool) {
	user := c.MustGet("user").(models.User)
	if user.Role != "professionnel" && user.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux professionnels"})
		return user, false
	}
	return user, true
}

func acheteur(c *gin.Context) (models.User, bool) {
	user := c.MustGet("user").(models.User)
	if user.Role != "particulier" && user.Role != "professionnel" && user.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "Accès réservé aux acheteurs"})
		return user, false
	}
	return user, true
}

func GetProjets(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	projets := []models.Projet{}
	if database.DB.Where("utilisateur_id = ?", user.ID).Order("created_at desc").Find(&projets).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les projets"})
		return
	}
	c.JSON(200, projets)
}

func AccepterDon(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var annonce models.Annonce
		if err := tx.Where("id = ? AND statut = ? AND type = ? AND utilisateur_id <> ?", c.Param("id"), "approved", "donation", user.ID).First(&annonce).Error; err != nil {
			return err
		}
		result := tx.Model(&models.Annonce{}).Where("id = ? AND statut = ? AND type = ?", annonce.ID, "approved", "donation").Updates(map[string]interface{}{"statut": "reserved", "acquereur_id": user.ID, "notification": true})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		cle := fmt.Sprintf("don-reserve:%d:%d", annonce.ID, time.Now().UnixNano())
		if err := notifierDans(tx, annonce.UtilisateurID, cle, "Votre don « "+annonce.Titre+" » a été réservé."); err != nil {
			return err
		}
		return notifierDans(tx, user.ID, cle, "Votre réservation du don « "+annonce.Titre+" » est confirmée.")
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(409, gin.H{"error": "Don indisponible"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de confirmer le don"})
		return
	}
	c.Status(204)
}

func GetMesDons(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	dons := []models.Annonce{}
	if database.DB.Where("acquereur_id = ? AND statut = ?", user.ID, "reserved").Find(&dons).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les dons"})
		return
	}
	c.JSON(200, dons)
}

func ModifierDon(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	changes := map[string]interface{}{"notification": true}
	if c.Param("action") == "confirmer" {
		changes["statut"] = "sold"
	} else if c.Param("action") == "annuler" {
		changes["statut"] = "approved"
		changes["acquereur_id"] = 0
	} else {
		c.JSON(400, gin.H{"error": "Action invalide"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var annonce models.Annonce
		if err := tx.Where("id = ? AND acquereur_id = ? AND statut = ?", c.Param("id"), user.ID, "reserved").First(&annonce).Error; err != nil {
			return err
		}
		result := tx.Model(&models.Annonce{}).Where("id = ? AND acquereur_id = ? AND statut = ?", annonce.ID, user.ID, "reserved").Updates(changes)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		if c.Param("action") == "confirmer" {
			cle := fmt.Sprintf("don-recupere:%d", annonce.ID)
			if err := notifierDans(tx, annonce.UtilisateurID, cle, "Le don « "+annonce.Titre+" » a été récupéré."); err != nil {
				return err
			}
			return notifierDans(tx, user.ID, cle, "Vous avez confirmé la récupération de « "+annonce.Titre+" ».")
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": "Don introuvable"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de modifier le don"})
		return
	}
	c.Status(204)
}

func ContactDon(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var annonce models.Annonce
	if database.DB.Where("id = ? AND statut IN ?", c.Param("id"), []string{"reserved", "sold"}).First(&annonce).Error != nil {
		c.JSON(404, gin.H{"error": "Don introuvable"})
		return
	}
	var contactID uint
	if annonce.UtilisateurID == user.ID {
		contactID = annonce.AcquereurID
	}
	if annonce.AcquereurID == user.ID {
		contactID = annonce.UtilisateurID
	}
	if contactID == 0 {
		c.JSON(403, gin.H{"error": "Accès refusé"})
		return
	}
	var contact models.User
	if database.DB.First(&contact, contactID).Error != nil {
		c.JSON(404, gin.H{"error": "Contact introuvable"})
		return
	}
	c.JSON(200, gin.H{"nom": strings.TrimSpace(contact.Prenom + " " + contact.Nom), "email": contact.Email})
}

func EnregistrerProjet(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	var input models.Projet
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2*1024*1024)
	if c.ShouldBindJSON(&input) != nil {
		c.JSON(400, gin.H{"error": "Informations invalides"})
		return
	}
	input.Titre = strings.TrimSpace(input.Titre)
	input.Description = strings.TrimSpace(input.Description)
	input.SourceCO2 = strings.TrimSpace(input.SourceCO2)
	if input.Titre == "" || len(input.Titre) > 400 || input.Description == "" || len(input.Description) > 3200 || input.Impact < 0 || !contient([]string{"wood", "metal", "textile", "plastic", "other"}, input.Categorie) || !contient([]string{"en_preparation", "en_cours", "termine"}, input.Statut) || len(input.PhotoAvant) > 3000000 || len(input.PhotoApres) > 3000000 || len(input.Etapes) > 50 {
		c.JSON(400, gin.H{"error": "Informations du projet invalides"})
		return
	}
	if input.NombrePieces < 0 || input.NombrePieces > 10000 || input.PoidsUnitaire < 0 || input.PoidsUnitaire > 10000 || input.FacteurCO2 < 0 || input.FacteurCO2 > 10000 || len(input.SourceCO2) > 500 || (input.FacteurCO2 > 0 && input.SourceCO2 == "") {
		c.JSON(400, gin.H{"error": "Informations d'impact invalides"})
		return
	}
	if input.NombrePieces > 0 {
		input.Impact = math.Round(float64(input.NombrePieces)*input.PoidsUnitaire*100) / 100
	}
	input.ImpactCO2 = math.Round(input.Impact*input.FacteurCO2*100) / 100
	if (input.PhotoAvant != "" && !photoValide(input.PhotoAvant)) || (input.PhotoApres != "" && !photoValide(input.PhotoApres)) {
		c.JSON(400, gin.H{"error": "Photo invalide ou trop grande"})
		return
	}
	for _, etape := range input.Etapes {
		if len(etape) > 1000 {
			c.JSON(400, gin.H{"error": "Étape trop longue"})
			return
		}
	}
	var projet models.Projet
	if c.Request.Method == http.MethodPut {
		if database.DB.Where("utilisateur_id = ?", user.ID).First(&projet, c.Param("id")).Error != nil {
			c.JSON(404, gin.H{"error": "Projet introuvable"})
			return
		}
	}
	projet.Titre = input.Titre
	projet.Description = input.Description
	projet.Categorie = input.Categorie
	projet.Statut = input.Statut
	projet.Impact = input.Impact
	projet.NombrePieces = input.NombrePieces
	projet.PoidsUnitaire = input.PoidsUnitaire
	projet.FacteurCO2 = input.FacteurCO2
	projet.SourceCO2 = input.SourceCO2
	projet.ImpactCO2 = input.ImpactCO2
	projet.PhotoAvant = input.PhotoAvant
	projet.PhotoApres = input.PhotoApres
	projet.Etapes = input.Etapes
	projet.Publie = input.Publie
	projet.UtilisateurID = user.ID
	if database.DB.Save(&projet).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'enregistrer le projet"})
		return
	}
	c.JSON(200, projet)
}

func SupprimerProjet(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	result := database.DB.Where("id = ? AND utilisateur_id = ?", c.Param("id"), user.ID).Delete(&models.Projet{})
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de supprimer le projet"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Projet introuvable"})
		return
	}
	c.Status(204)
}

func DemanderMiseEnAvant(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var projet models.Projet
		if err := tx.Where("id = ? AND utilisateur_id = ? AND publie = ?", c.Param("id"), user.ID, true).First(&projet).Error; err != nil {
			return err
		}
		if projet.StatutMiseEnAvant == "en_attente" || projet.StatutMiseEnAvant == "acceptee" || (projet.MiseEnAvant && projet.StatutMiseEnAvant == "") || (projet.SponsoriseJusqua != nil && projet.SponsoriseJusqua.After(time.Now())) {
			return errors.New("demande déjà active")
		}
		result := tx.Model(&models.Projet{}).Where("id = ? AND utilisateur_id = ? AND publie = ? AND COALESCE(statut_mise_en_avant, '') NOT IN ?", projet.ID, user.ID, true, []string{"en_attente", "acceptee"}).Updates(map[string]interface{}{"mise_en_avant": true, "statut_mise_en_avant": "en_attente", "motif_mise_en_avant": ""})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("demande déjà active")
		}
		var salaries []models.User
		if err := tx.Where("role IN ?", []string{"salarie", "admin"}).Find(&salaries).Error; err != nil {
			return err
		}
		cle := fmt.Sprintf("mise-en-avant:%d:%d", projet.ID, time.Now().UnixNano())
		for _, salarie := range salaries {
			if err := notifierDans(tx, salarie.ID, cle, "Une demande de mise en avant attend votre décision : "+projet.Titre); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": "Projet publié introuvable"})
		return
	}
	if err != nil && err.Error() == "demande déjà active" {
		c.JSON(409, gin.H{"error": "Demande déjà en cours"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible d'envoyer la demande"})
		return
	}
	c.Status(204)
}

func GetDemandesMiseEnAvant(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	if user.Role != "salarie" && user.Role != "admin" {
		c.JSON(403, gin.H{"error": "Accès réservé aux salariés"})
		return
	}
	projets := []models.Projet{}
	if database.DB.Where("(statut_mise_en_avant = ? OR (COALESCE(statut_mise_en_avant, '') = '' AND mise_en_avant = ?)) AND publie = ?", "en_attente", true, true).Order("updated_at asc").Find(&projets).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les demandes"})
		return
	}
	c.JSON(200, projets)
}

func DeciderMiseEnAvant(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	if user.Role != "salarie" && user.Role != "admin" {
		c.JSON(403, gin.H{"error": "Accès réservé aux salariés"})
		return
	}
	var input struct {
		Statut string `json:"statut"`
		Motif  string `json:"motif"`
	}
	if c.ShouldBindJSON(&input) != nil || !contient([]string{"acceptee", "refusee"}, input.Statut) {
		c.JSON(400, gin.H{"error": "Décision invalide"})
		return
	}
	input.Motif = strings.TrimSpace(input.Motif)
	if len(input.Motif) > 500 || (input.Statut == "refusee" && input.Motif == "") {
		c.JSON(400, gin.H{"error": "Indiquez un motif de refus"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var projet models.Projet
		condition := "(statut_mise_en_avant = ? OR (COALESCE(statut_mise_en_avant, '') = '' AND mise_en_avant = ?))"
		if err := tx.Where("id = ? AND "+condition+" AND publie = ?", c.Param("id"), "en_attente", true, true).First(&projet).Error; err != nil {
			return err
		}
		result := tx.Model(&projet).Where(condition, "en_attente", true).Updates(map[string]interface{}{"statut_mise_en_avant": input.Statut, "motif_mise_en_avant": input.Motif})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		message := "Votre demande de mise en avant pour « " + projet.Titre + " » a été acceptée. Vous pouvez créer une campagne."
		if input.Statut == "refusee" {
			message = "Votre demande de mise en avant pour « " + projet.Titre + " » a été refusée : " + input.Motif
		}
		return notifierDans(tx, projet.UtilisateurID, fmt.Sprintf("decision-projet:%d:%d", projet.ID, time.Now().UnixNano()), message)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(404, gin.H{"error": "Demande introuvable ou déjà traitée"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de traiter la demande"})
		return
	}
	c.Status(204)
}

func presentationFacture(facture *models.Facture) {
	if strings.HasPrefix(facture.Numero, "DEMO-") {
		facture.Numero = "FAC-" + strings.TrimPrefix(facture.Numero, "DEMO-")
	}
	facture.Description = strings.ReplaceAll(facture.Description, "Abonnement Premium fictif", "Abonnement Premium")
	facture.Description = strings.ReplaceAll(facture.Description, "Campagne publicitaire fictive", "Campagne publicitaire")
	facture.Description = strings.ReplaceAll(facture.Description, "Achat fictif de", "Achat de")
	for i := range facture.Lignes {
		if facture.Lignes[i].Titre == "Abonnement Premium fictif" {
			facture.Lignes[i].Titre = "Abonnement Premium"
		} else if strings.HasPrefix(facture.Lignes[i].Titre, "Mise en avant fictive : ") {
			facture.Lignes[i].Titre = strings.Replace(facture.Lignes[i].Titre, "Mise en avant fictive : ", "Mise en avant : ", 1)
		}
	}
}

func GetFactures(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	factures := []models.Facture{}
	if database.DB.Where("utilisateur_id = ?", user.ID).Order("created_at desc").Find(&factures).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les factures"})
		return
	}
	for i := range factures {
		presentationFacture(&factures[i])
	}
	c.JSON(200, factures)
}

func TelechargerFacture(c *gin.Context) {
	user, ok := acheteur(c)
	if !ok {
		return
	}
	var facture models.Facture
	if database.DB.Where("utilisateur_id = ?", user.ID).First(&facture, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Facture introuvable"})
		return
	}
	pdf, err := obtenirFacturePDF(c.Request.Context(), facture)
	if err != nil {
		c.JSON(503, gin.H{"error": "Génération PDF indisponible : vérifiez wkhtmltopdf"})
		return
	}
	c.Header("Content-Disposition", "attachment; filename=facture.pdf")
	c.Data(200, "application/pdf", pdf)
}

func genererFacturePDF(parent context.Context, facture models.Facture) ([]byte, error) {
	presentationFacture(&facture)
	tmpl, err := template.New("facture").Funcs(template.FuncMap{"prix": func(centimes int64) string { return fmt.Sprintf("%.2f", float64(centimes)/100) }}).Parse(`<html><head><meta charset="utf-8"><style>body{font-family:Arial,sans-serif;color:#244b38;padding:30px}h1{font-size:24px}table{width:100%;border-collapse:collapse;margin:25px 0}td,th{padding:10px;border-bottom:1px solid #ddd;text-align:left}.total{text-align:right;font-size:18px;font-weight:bold}.notice{padding:12px;background:#edf2e8}</style></head><body><h1>Facture - {{.Description}}</h1><p>Numéro : {{.Numero}}</p><p>Date : {{.CreatedAt.Format "02/01/2006"}}</p><p>Client : {{.Client}}<br>{{.Adresse}}</p><p>{{.Description}}</p>{{if .Lignes}}<table><thead><tr><th>Article</th><th>Prix</th></tr></thead><tbody>{{range .Lignes}}<tr><td>{{.Titre}}</td><td>{{prix .PrixCentimes}} EUR</td></tr>{{end}}</tbody></table>{{end}}<p class="total">Total : {{printf "%.2f" .Montant}} EUR</p></body></html>`)
	if err != nil {
		return nil, err
	}
	var html bytes.Buffer
	if err := tmpl.Execute(&html, facture); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, 45*time.Second)
	defer cancel()
	programme := os.Getenv("WKHTMLTOPDF_PATH")
	if programme == "" {
		programme = "wkhtmltopdf"
	}
	cmd := exec.CommandContext(ctx, programme, "--quiet", "--disable-javascript", "--disable-local-file-access", "-", "-")
	cmd.Stdin = &html
	pdf, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return pdf, nil
}

func RecupererObjet(c *gin.Context) {
	user, ok := professionnel(c)
	if !ok {
		return
	}
	var input struct {
		Code string `json:"code"`
	}
	if c.ShouldBindJSON(&input) != nil || strings.TrimSpace(input.Code) == "" || len(input.Code) > 100 {
		c.JSON(400, gin.H{"error": "Code invalide"})
		return
	}
	code := strings.TrimSpace(input.Code)
	depots := []models.Depot{}
	query := database.DB.Where("code_barre = ? AND statut = ? AND recuperateur_id = ?", code, "reserved", user.ID).Limit(2)
	if query.Find(&depots).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de vérifier le code"})
		return
	}
	if len(depots) != 1 {
		c.JSON(404, gin.H{"error": "Code inconnu, expiré ou déjà utilisé"})
		return
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Depot{}).Where("id = ? AND statut = ? AND recuperateur_id = ?", depots[0].ID, "reserved", user.ID).Updates(map[string]interface{}{"statut": "recovered", "notification": true})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errors.New("objet déjà récupéré")
		}
		cle := fmt.Sprintf("depot-recupere:%d", depots[0].ID)
		if err := notifierDans(tx, depots[0].UtilisateurID, cle, "Votre objet déposé en conteneur a été récupéré."); err != nil {
			return err
		}
		return notifierDans(tx, user.ID, cle, "La récupération de l'objet en conteneur est enregistrée.")
	})
	if err != nil {
		if err.Error() == "objet déjà récupéré" {
			c.JSON(409, gin.H{"error": "Objet déjà récupéré"})
			return
		}
		c.JSON(500, gin.H{"error": "Impossible d'enregistrer la récupération"})
		return
	}
	c.Status(204)
}

func GetProjetsPublies(c *gin.Context) {
	projets := []models.Projet{}
	if database.DB.Where("publie = ?", true).Order("created_at desc").Find(&projets).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les projets"})
		return
	}
	now := time.Now().UTC()
	sort.SliceStable(projets, func(i, j int) bool {
		premier := projets[i].SponsoriseJusqua != nil && projets[i].SponsoriseJusqua.After(now)
		second := projets[j].SponsoriseJusqua != nil && projets[j].SponsoriseJusqua.After(now)
		return premier && !second
	})
	var comptes []struct {
		ProjetID uint
		Total    int64
	}
	if database.DB.Model(&models.ProjetLike{}).Select("projet_id, count(*) as total").Group("projet_id").Scan(&comptes).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les mentions J'aime"})
		return
	}
	likes := map[uint]int64{}
	for _, compte := range comptes {
		likes[compte.ProjetID] = compte.Total
	}
	type projetAvecLikes struct {
		models.Projet
		Likes int64 `json:"likes"`
	}
	resultat := []projetAvecLikes{}
	for _, projet := range projets {
		resultat = append(resultat, projetAvecLikes{Projet: projet, Likes: likes[projet.ID]})
	}
	c.JSON(200, resultat)
}

func GetCommentairesProjet(c *gin.Context) {
	var projet models.Projet
	if database.DB.Where("publie = ?", true).First(&projet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Projet introuvable"})
		return
	}
	commentaires := []models.ProjetCommentaire{}
	if database.DB.Where("projet_id = ?", projet.ID).Order("created_at asc").Find(&commentaires).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les commentaires"})
		return
	}
	var likes int64
	if database.DB.Model(&models.ProjetLike{}).Where("projet_id = ?", projet.ID).Count(&likes).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les mentions J'aime"})
		return
	}
	c.JSON(200, gin.H{"commentaires": commentaires, "likes": likes})
}

func AjouterCommentaireProjet(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var projet models.Projet
	if database.DB.Where("publie = ?", true).First(&projet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Projet introuvable"})
		return
	}
	var input struct {
		Contenu string `json:"contenu"`
	}
	if c.ShouldBindJSON(&input) != nil || strings.TrimSpace(input.Contenu) == "" || len(input.Contenu) > 2000 {
		c.JSON(400, gin.H{"error": "Commentaire invalide"})
		return
	}
	commentaire := models.ProjetCommentaire{ProjetID: projet.ID, AuteurID: user.ID, Auteur: strings.TrimSpace(user.Prenom + " " + user.Nom), Contenu: strings.TrimSpace(input.Contenu)}
	if database.DB.Create(&commentaire).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'envoyer le commentaire"})
		return
	}
	c.JSON(201, commentaire)
}

func AimerProjet(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var projet models.Projet
	if database.DB.Where("publie = ?", true).First(&projet, c.Param("id")).Error != nil {
		c.JSON(404, gin.H{"error": "Projet introuvable"})
		return
	}
	var like models.ProjetLike
	err := database.DB.Unscoped().Where("projet_id = ? AND utilisateur_id = ?", projet.ID, user.ID).First(&like).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		like = models.ProjetLike{ProjetID: projet.ID, UtilisateurID: user.ID}
		if database.DB.Create(&like).Error != nil {
			c.JSON(500, gin.H{"error": "Impossible d'aimer le projet"})
			return
		}
	} else if err != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger la mention"})
		return
	} else if like.DeletedAt.Valid {
		if database.DB.Unscoped().Model(&like).Update("deleted_at", nil).Error != nil {
			c.JSON(500, gin.H{"error": "Impossible d'aimer le projet"})
			return
		}
	} else {
		if database.DB.Delete(&like).Error != nil {
			c.JSON(500, gin.H{"error": "Impossible de retirer la mention"})
			return
		}
	}
	c.Status(204)
}
