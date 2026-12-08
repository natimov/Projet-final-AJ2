package database

import (
	"log"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"meridian/back/api/models"
)

var DB *gorm.DB

func Connect() {
	database, err := gorm.Open(sqlite.Open("meridian.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Erreur de connexion à la base de données : ", err)
	}

	database.AutoMigrate(&models.User{}, &models.Prestation{}, &models.CategoriePrestation{}, &models.Evenement{}, &models.Annonce{}, &models.Depot{}, &models.Conseil{}, &models.FavoriConseil{}, &models.Reservation{}, &models.ForumSujet{}, &models.ForumMessage{}, &models.ForumSignalement{}, &models.ForumModeration{}, &models.Notification{}, &models.PushConfig{}, &models.PushAbonnement{}, &models.Projet{}, &models.Facture{}, &models.ProjetCommentaire{}, &models.ProjetLike{}, &models.Portefeuille{}, &models.PanierArticle{}, &models.PanierCampagne{}, &models.PanierFormation{}, &models.Abonnement{}, &models.Contrat{})

	DB = database
}
