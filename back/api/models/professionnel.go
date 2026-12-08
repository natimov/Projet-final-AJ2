package models

import (
	"gorm.io/gorm"
	"time"
)

type Projet struct {
	gorm.Model
	UtilisateurID     uint       `json:"-" gorm:"index"`
	Titre             string     `json:"titre"`
	Description       string     `json:"description"`
	Categorie         string     `json:"categorie"`
	Statut            string     `json:"statut"`
	Impact            float64    `json:"impact"`
	NombrePieces      int        `json:"nombre_pieces"`
	PoidsUnitaire     float64    `json:"poids_unitaire"`
	FacteurCO2        float64    `json:"facteur_co2"`
	SourceCO2         string     `json:"source_co2"`
	ImpactCO2         float64    `json:"impact_co2"`
	PhotoAvant        string     `json:"photoAvant"`
	PhotoApres        string     `json:"photoApres"`
	Etapes            []string   `json:"etapes" gorm:"serializer:json"`
	Publie            bool       `json:"publie"`
	MiseEnAvant       bool       `json:"mise_en_avant"`
	StatutMiseEnAvant string     `json:"statut_mise_en_avant" gorm:"default:''"`
	MotifMiseEnAvant  string     `json:"motif_mise_en_avant"`
	SponsoriseJusqua  *time.Time `json:"sponsorise_jusqua"`
}

type Facture struct {
	gorm.Model
	EmailEnvoye   bool           `json:"-"`
	UtilisateurID uint           `json:"-" gorm:"index"`
	Numero        string         `json:"numero" gorm:"uniqueIndex"`
	Description   string         `json:"description"`
	Montant       float64        `json:"montant"`
	Client        string         `json:"client"`
	Adresse       string         `json:"adresse"`
	Fictive       bool           `json:"fictive"`
	Lignes        []LigneFacture `json:"lignes" gorm:"serializer:json"`
}

type LigneFacture struct {
	Titre        string `json:"titre"`
	PrixCentimes int64  `json:"prix_centimes"`
	Type         string `json:"type,omitempty"`
	AuteurID     uint   `json:"auteur_id,omitempty"`
}

type Portefeuille struct {
	gorm.Model
	UtilisateurID uint `gorm:"uniqueIndex"`
	SoldeCentimes int64
}

type Abonnement struct {
	gorm.Model
	UtilisateurID  uint      `json:"-" gorm:"uniqueIndex"`
	Offre          string    `json:"offre"`
	PrixCentimes   int64     `json:"prix_centimes"`
	Debut          time.Time `json:"debut"`
	Fin            time.Time `json:"fin"`
	Renouvellement bool      `json:"renouvellement"`
	Statut         string    `json:"statut"`
}

type Contrat struct {
	gorm.Model
	UtilisateurID uint       `json:"-" gorm:"index"`
	Numero        string     `json:"numero" gorm:"uniqueIndex"`
	Type          string     `json:"type"`
	AbonnementID  uint       `json:"-" gorm:"index"`
	ProjetID      uint       `json:"-"`
	ProjetTitre   string     `json:"projet_titre"`
	Client        string     `json:"client"`
	Adresse       string     `json:"adresse"`
	PrixCentimes  int64      `json:"prix_centimes"`
	Debut         time.Time  `json:"debut"`
	Fin           *time.Time `json:"fin"`
	Statut        string     `json:"statut"`
	Fictif        bool       `json:"fictif"`
}

type PanierArticle struct {
	ID            uint `gorm:"primaryKey"`
	UtilisateurID uint `gorm:"uniqueIndex:panier_utilisateur_annonce"`
	AnnonceID     uint `gorm:"uniqueIndex:panier_utilisateur_annonce"`
}

type PanierCampagne struct {
	ID            uint `gorm:"primaryKey"`
	UtilisateurID uint `gorm:"uniqueIndex:panier_utilisateur_projet"`
	ProjetID      uint `gorm:"uniqueIndex:panier_utilisateur_projet"`
}

type PanierFormation struct {
	ID            uint `gorm:"primaryKey"`
	UtilisateurID uint `gorm:"uniqueIndex:panier_utilisateur_formation"`
	PrestationID  uint `gorm:"uniqueIndex:panier_utilisateur_formation"`
}

type ProjetCommentaire struct {
	gorm.Model
	ProjetID uint   `json:"projet_id" gorm:"index"`
	AuteurID uint   `json:"-"`
	Auteur   string `json:"auteur"`
	Contenu  string `json:"contenu"`
}

type ProjetLike struct {
	gorm.Model
	ProjetID      uint `gorm:"uniqueIndex:projet_like"`
	UtilisateurID uint `gorm:"uniqueIndex:projet_like"`
}
