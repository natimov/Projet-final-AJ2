package models

import "gorm.io/gorm"

type Conseil struct {
	gorm.Model
	Titre     string `json:"title"`
	Contenu   string `json:"content"`
	Categorie string `json:"category"`
	MotsCles  string `json:"keywords"`
	Image     string `json:"image"`
	AuteurID  uint   `json:"-" gorm:"index"`
	Auteur    string `json:"author"`
	Statut    string `json:"status" gorm:"index"`
}

type FavoriConseil struct {
	ID            uint `gorm:"primaryKey"`
	UtilisateurID uint `gorm:"uniqueIndex:idx_conseil_favori"`
	ConseilID     uint `gorm:"uniqueIndex:idx_conseil_favori"`
}
