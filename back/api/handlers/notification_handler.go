package handlers

import (
	"crypto/tls"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func notifier(userID uint, cle, message string) error {
	return notifierDans(database.DB, userID, cle, message)
}

func notifierDans(db *gorm.DB, userID uint, cle, message string) error {
	if userID == 0 {
		return nil
	}
	n := models.Notification{UtilisateurID: userID, Cle: cle, Message: message}
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&n).Error
}

func GetNotifications(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	notifications := []models.Notification{}
	if database.DB.Where("utilisateur_id = ?", user.ID).Order("created_at desc").Limit(100).Find(&notifications).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de charger les notifications"})
		return
	}
	c.JSON(200, notifications)
}

func LireNotification(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	result := database.DB.Model(&models.Notification{}).Where("id = ? AND utilisateur_id = ?", c.Param("id"), user.ID).Update("lue", true)
	if result.Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de modifier la notification"})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(404, gin.H{"error": "Notification introuvable"})
		return
	}
	c.Status(204)
}

func rappels() {
	now := time.Now()
	var events []models.Evenement
	if database.DB.Where("salarie_id > 0").Find(&events).Error == nil {
		for _, e := range events {
			date, err := time.ParseInLocation("2006-01-02T15:04", e.DateDebut, time.Local)
			if err == nil && date.After(now) && !date.After(now.Add(24*time.Hour)) {
				notifier(e.SalarieID, "event:"+strconv.Itoa(int(e.ID))+":"+e.DateDebut, "Rappel : "+e.Titre+" le "+e.DateDebut+" à "+e.Lieu)
			}
		}
	}
	var formations []models.Prestation
	if database.DB.Where("statut = ? AND animateur_id > 0", "published").Find(&formations).Error == nil {
		for _, f := range formations {
			date, err := time.ParseInLocation("2006-01-02T15:04", f.Date, time.Local)
			if err != nil || !date.After(now) || date.After(now.Add(24*time.Hour)) {
				continue
			}
			key := "formation:" + strconv.Itoa(int(f.ID)) + ":" + f.Date
			message := "Rappel : " + f.Nom + " le " + f.Date + " à " + f.Lieu
			notifier(f.AnimateurID, key, message)
			var reservations []models.Reservation
			if database.DB.Where("type_activite = ? AND activite_id = ? AND statut = ?", "offering", f.ID, "confirmed").Find(&reservations).Error == nil {
				for _, r := range reservations {
					notifier(r.UtilisateurID, key, message)
				}
			}
		}
	}
	envoyerNotifications()
	envoyerPush()
}

func envoyerNotifications() {
	host, port, from := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"), os.Getenv("SMTP_FROM")
	adresseExpediteur, err := mail.ParseAddress(from)
	if host == "" || port == "" || err != nil || adresseExpediteur.Address != from {
		return
	}
	var notifications []models.Notification
	if database.DB.Where("email_envoye = ?", false).Order("created_at asc").Limit(100).Find(&notifications).Error != nil {
		return
	}
	for _, n := range notifications {
		var user models.User
		if database.DB.First(&user, n.UtilisateurID).Error != nil {
			continue
		}
		adresseDestinataire, err := mail.ParseAddress(user.Email)
		if err != nil || adresseDestinataire.Address != user.Email {
			continue
		}
		var auth smtp.Auth
		if os.Getenv("SMTP_USER") != "" {
			auth = smtp.PlainAuth("", os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASSWORD"), host)
		}
		message := []byte("From: " + from + "\r\nTo: " + user.Email + "\r\nSubject: UpcycleConnect\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + n.Message + "\r\n")
		if envoyerEmail(host, port, from, user.Email, auth, message) == nil {
			database.DB.Model(&n).Update("email_envoye", true)
		}
	}
}

func envoyerEmail(host, port, from, destinataire string, auth smtp.Auth, message []byte) error {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
		return err
	}
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	if err := client.Mail(from); err != nil {
		return err
	}
	if err := client.Rcpt(destinataire); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := writer.Write(message); err != nil {
		writer.Close()
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}
