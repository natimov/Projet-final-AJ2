package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

type transactionAdmin struct {
	ID       string    `json:"id"`
	Titre    string    `json:"titre"`
	Auteur   string    `json:"auteur"`
	Acheteur string    `json:"acheteur"`
	Prix     float64   `json:"prix"`
	Date     time.Time `json:"date"`
	Type     string    `json:"type"`
}

func GetTransactionsAdmin(c *gin.Context) {
	var factures []models.Facture
	var users []models.User
	if database.DB.Order("created_at desc").Find(&factures).Error != nil ||
		database.DB.Unscoped().Find(&users).Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Impossible de charger les transactions"})
		return
	}
	noms := map[uint]string{}
	for _, user := range users {
		noms[user.ID] = strings.TrimSpace(user.Prenom + " " + user.Nom)
	}
	transactions := []transactionAdmin{}
	for _, facture := range factures {
		for index, ligne := range facture.Lignes {
			transaction := transactionAdmin{ID: facture.Numero + "-" + fmt.Sprint(index), Titre: ligne.Titre, Acheteur: facture.Client, Prix: float64(ligne.PrixCentimes) / 100, Date: facture.CreatedAt, Type: "Autre achat"}
			if noms[facture.UtilisateurID] != "" {
				transaction.Acheteur = noms[facture.UtilisateurID]
			}
			if ligne.Type != "" {
				transaction.Type = ligne.Type
				transaction.Auteur = noms[ligne.AuteurID]
			}
			transactions = append(transactions, transaction)
		}
	}
	c.JSON(http.StatusOK, transactions)
}
