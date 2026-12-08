package models

import (
	"time"

	"gorm.io/gorm"
)

type Reservation struct {
	gorm.Model
	UtilisateurID       uint       `json:"-" gorm:"uniqueIndex:reservation_unique"`
	TypeActivite        string     `json:"type" gorm:"uniqueIndex:reservation_unique"`
	ActiviteID          uint       `json:"activite_id" gorm:"uniqueIndex:reservation_unique"`
	Statut              string     `json:"statut"`
	MontantPayeCentimes int64      `json:"-"`
	ConfirmeeLe         *time.Time `json:"confirmee_le"`
}
