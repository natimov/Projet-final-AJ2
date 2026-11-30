package models

import "gorm.io/gorm"

type Annonce struct {
	gorm.Model
	UtilisateurID uint     `json:"utilisateur_id" gorm:"index"`
	Titre         string   `json:"title"`
	Description   string   `json:"description"`
	Categorie     string   `json:"category"`
	Etat          string   `json:"condition"`
	Lieu          string   `json:"location"`
	Type          string   `json:"type"`
	Prix          float64  `json:"price"`
	Photos        []string `json:"photos" gorm:"serializer:json"`
	Statut        string   `json:"status" gorm:"index"`
	Motif         string   `json:"reason"`
	Notification  bool     `json:"notification"`
}
