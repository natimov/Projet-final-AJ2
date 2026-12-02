package models

import "gorm.io/gorm"

type Evenement struct {
	gorm.Model
	SalarieID    uint   `json:"salarie_id"`
	Type         string `json:"type"`
	Titre        string `json:"titre"`
	DateDebut    string `json:"date_debut"`
	DateFin      string `json:"date_fin"`
	Lieu         string `json:"lieu"`
	Public       bool   `json:"public" gorm:"default:false"`
	NombrePlaces int    `json:"nombre_places"`
}
