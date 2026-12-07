package models

import (
	"time"

	"gorm.io/gorm"
)

type Annonce struct {
	gorm.Model
	UtilisateurID      uint       `json:"utilisateur_id" gorm:"index"`
	Auteur             string     `json:"author,omitempty" gorm:"-"`
	AcquereurID        uint       `json:"acquereur_id"`
	Titre              string     `json:"title"`
	Description        string     `json:"description"`
	Categorie          string     `json:"category"`
	ProjetPotentiel    string     `json:"project_idea"`
	Etat               string     `json:"condition"`
	Lieu               string     `json:"location"`
	Type               string     `json:"type"`
	Prix               float64    `json:"price"`
	CommissionCentimes int64      `json:"commission_centimes"`
	VenduLe            *time.Time `json:"vendu_le"`
	Photos             []string   `json:"photos" gorm:"serializer:json"`
	Statut             string     `json:"status" gorm:"index"`
	Motif              string     `json:"reason"`
	Notification       bool       `json:"notification"`
}
