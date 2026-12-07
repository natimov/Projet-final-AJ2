package models

import "gorm.io/gorm"

type Depot struct {
	gorm.Model
	UtilisateurID  uint     `json:"utilisateur_id" gorm:"index"`
	Description    string   `json:"description"`
	Categorie      string   `json:"category"`
	Lieu           string   `json:"location"`
	Dimensions     string   `json:"dimensions"`
	Poids          float64  `json:"weight"`
	Photos         []string `json:"photos" gorm:"serializer:json"`
	Statut         string   `json:"status" gorm:"index"`
	Motif          string   `json:"reason"`
	Conteneur      string   `json:"container"`
	Code           string   `json:"code"`
	CodeBarre      string   `json:"barcode"`
	DateLimite     string   `json:"deadline"`
	Notification   bool     `json:"notification"`
	RecuperateurID uint     `json:"recuperateur_id"`
}
