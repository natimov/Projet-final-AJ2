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
