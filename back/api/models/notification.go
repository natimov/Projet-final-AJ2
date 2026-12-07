package models

import "gorm.io/gorm"

type Notification struct {
	gorm.Model
	UtilisateurID uint   `json:"-" gorm:"uniqueIndex:notification_unique"`
	Cle           string `json:"-" gorm:"uniqueIndex:notification_unique"`
	Message       string `json:"message"`
	Lue           bool   `json:"lue"`
	EmailEnvoye   bool   `json:"-"`
}

type PushConfig struct {
	ID          uint `gorm:"primaryKey"`
	ClePublique string
	ClePrivee   string `json:"-"`
}

type PushAbonnement struct {
	ID                   uint   `gorm:"primaryKey"`
	UtilisateurID        uint   `gorm:"index"`
	Endpoint             string `gorm:"uniqueIndex"`
	Cle                  string
	Secret               string
	DerniereNotification uint
}
