package models

import "gorm.io/gorm"

type ForumSujet struct {
	gorm.Model
	Titre      string `json:"titre"`
	AuteurID   uint   `json:"auteur_id"`
	Auteur     string `json:"auteur"`
	Verrouille bool   `json:"verrouille"`
}

type ForumMessage struct {
	gorm.Model
	SujetID  uint   `json:"sujet_id" gorm:"index"`
	AuteurID uint   `json:"auteur_id"`
	Auteur   string `json:"auteur"`
	Contenu  string `json:"contenu"`
}

type ForumSignalement struct {
	gorm.Model
	MessageID uint   `json:"message_id" gorm:"index"`
	AuteurID  uint   `json:"auteur_id"`
	Motif     string `json:"motif"`
	Statut    string `json:"statut"`
	Decision  string `json:"decision"`
}

type ForumModeration struct {
	gorm.Model
	ModerateurID uint   `json:"moderateur_id"`
	MessageID    uint   `json:"message_id"`
	SujetID      uint   `json:"sujet_id"`
	Action       string `json:"action"`
	Motif        string `json:"motif"`
}
