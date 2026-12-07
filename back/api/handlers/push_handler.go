package handlers

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"meridian/back/api/database"
	"meridian/back/api/models"
)

func configPush() (models.PushConfig, error) {
	var config models.PushConfig
	err := database.DB.First(&config, 1).Error
	if err == nil {
		return config, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return config, err
	}
	privee, publique, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return config, err
	}
	config = models.PushConfig{ID: 1, ClePublique: publique, ClePrivee: privee}
	if err := database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&config).Error; err != nil {
		return config, err
	}
	err = database.DB.First(&config, 1).Error
	return config, err
}

func GetClePush(c *gin.Context) {
	config, err := configPush()
	if err != nil {
		c.JSON(500, gin.H{"error": "Notifications indisponibles"})
		return
	}
	c.JSON(200, gin.H{"cle": config.ClePublique})
}

func endpointPushValide(endpoint string) bool {
	adresse, err := url.Parse(endpoint)
	if err != nil || len(endpoint) > 2000 || adresse.Scheme != "https" || adresse.User != nil || adresse.Port() != "" {
		return false
	}
	hote := strings.ToLower(adresse.Hostname())
	return hote == "fcm.googleapis.com" || hote == "updates.push.services.mozilla.com" || strings.HasSuffix(hote, ".push.apple.com") || strings.HasSuffix(hote, ".notify.windows.com")
}

func EnregistrerPush(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var input webpush.Subscription
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&input) != nil || !endpointPushValide(input.Endpoint) {
		c.JSON(400, gin.H{"error": "Abonnement invalide"})
		return
	}
	cle, errCle := base64.RawURLEncoding.DecodeString(strings.TrimRight(input.Keys.P256dh, "="))
	secret, errSecret := base64.RawURLEncoding.DecodeString(strings.TrimRight(input.Keys.Auth, "="))
	if errCle != nil || errSecret != nil || len(cle) != 65 || cle[0] != 4 || len(secret) != 16 {
		c.JSON(400, gin.H{"error": "Clés invalides"})
		return
	}
	var abonnement models.PushAbonnement
	err := database.DB.Where("endpoint = ?", input.Endpoint).First(&abonnement).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(500, gin.H{"error": "Impossible d'activer les notifications"})
		return
	}
	if abonnement.ID == 0 || abonnement.UtilisateurID != user.ID {
		var dernier uint
		if database.DB.Model(&models.Notification{}).Where("utilisateur_id = ?", user.ID).Select("COALESCE(MAX(id), 0)").Scan(&dernier).Error != nil {
			c.JSON(500, gin.H{"error": "Impossible d'activer les notifications"})
			return
		}
		abonnement.DerniereNotification = dernier
	}
	abonnement.UtilisateurID = user.ID
	abonnement.Endpoint = input.Endpoint
	abonnement.Cle = input.Keys.P256dh
	abonnement.Secret = input.Keys.Auth
	if database.DB.Save(&abonnement).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible d'activer les notifications"})
		return
	}
	c.Status(204)
}

func SupprimerPush(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	var input struct {
		Endpoint string `json:"endpoint"`
	}
	if c.ShouldBindJSON(&input) != nil || !endpointPushValide(input.Endpoint) {
		c.JSON(400, gin.H{"error": "Abonnement invalide"})
		return
	}
	if database.DB.Where("utilisateur_id = ? AND endpoint = ?", user.ID, input.Endpoint).Delete(&models.PushAbonnement{}).Error != nil {
		c.JSON(500, gin.H{"error": "Impossible de désactiver les notifications"})
		return
	}
	c.Status(204)
}

func envoyerPush() {
	var abonnements []models.PushAbonnement
	if database.DB.Find(&abonnements).Error != nil || len(abonnements) == 0 {
		return
	}
	config, err := configPush()
	if err != nil {
		return
	}
	contact := os.Getenv("PUSH_CONTACT")
	if contact == "" {
		contact = "contact@example.com"
	}
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	for _, abonnement := range abonnements {
		var notifications []models.Notification
		if database.DB.Where("utilisateur_id = ? AND id > ?", abonnement.UtilisateurID, abonnement.DerniereNotification).Order("id asc").Limit(30).Find(&notifications).Error != nil {
			continue
		}
		for _, notification := range notifications {
			subscription := &webpush.Subscription{Endpoint: abonnement.Endpoint, Keys: webpush.Keys{P256dh: abonnement.Cle, Auth: abonnement.Secret}}
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			response, err := webpush.SendNotificationWithContext(ctx, []byte("Vous avez une nouvelle notification."), subscription, &webpush.Options{Subscriber: contact, VAPIDPublicKey: config.ClePublique, VAPIDPrivateKey: config.ClePrivee, HTTPClient: client, TTL: 3600})
			cancel()
			if err != nil {
				break
			}
			response.Body.Close()
			if response.StatusCode == 404 || response.StatusCode == 410 {
				database.DB.Delete(&abonnement)
				break
			}
			if response.StatusCode < 200 || response.StatusCode >= 300 {
				break
			}
			if database.DB.Model(&abonnement).Update("derniere_notification", notification.ID).Error != nil {
				break
			}
		}
	}
}
