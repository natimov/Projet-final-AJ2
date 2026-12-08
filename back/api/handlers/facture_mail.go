package handlers

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"log"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"os"
	"strings"
	"time"

	"meridian/back/api/database"
	"meridian/back/api/models"
)

var derniereFactureEmail uint

func envoyerFactures() {
	host, port, from := os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"), os.Getenv("SMTP_FROM")
	if host == "" && port == "" && from == "" {
		return
	}
	expediteur, err := mail.ParseAddress(from)
	if host == "" || port == "" || err != nil || expediteur.Address != from {
		log.Print("Configuration SMTP incomplète ou adresse d'expédition invalide")
		return
	}
	debut, err := time.Parse(time.RFC3339, os.Getenv("SMTP_NOT_BEFORE"))
	if err != nil {
		log.Print("Configuration SMTP : renseignez SMTP_NOT_BEFORE au format RFC3339")
		return
	}
	var factures []models.Facture
	if err := database.DB.Where("description = ? AND email_envoye = ? AND created_at >= ? AND id > ?", "Paiement du panier", false, debut, derniereFactureEmail).Order("id asc").Limit(100).Find(&factures).Error; err != nil {
		log.Print("Chargement des factures à envoyer impossible : ", err)
		return
	}
	if len(factures) == 0 {
		derniereFactureEmail = 0
		return
	}
	for _, facture := range factures {
		derniereFactureEmail = facture.ID
		var user models.User
		if err := database.DB.First(&user, facture.UtilisateurID).Error; err != nil {
			log.Print("Destinataire introuvable pour la facture ", facture.ID)
			continue
		}
		destinataire, err := mail.ParseAddress(user.Email)
		if err != nil || destinataire.Address != user.Email {
			log.Print("Adresse invalide pour la facture ", facture.ID)
			continue
		}
		pdf, err := obtenirFacturePDF(context.Background(), facture)
		if err != nil {
			log.Print("Génération PDF impossible pour la facture ", facture.ID, " : ", err)
			continue
		}
		var contenu bytes.Buffer
		multipartMail := multipart.NewWriter(&contenu)
		var texte strings.Builder
		texte.WriteString("Bonjour,\r\n\r\nVotre achat est confirmé :\r\n")
		for _, ligne := range facture.Lignes {
			fmt.Fprintf(&texte, "- %s : %.2f EUR\r\n", ligne.Titre, float64(ligne.PrixCentimes)/100)
		}
		fmt.Fprintf(&texte, "\r\nTotal : %.2f EUR\r\nVotre facture est en pièce jointe et reste disponible sur votre compte.\r\n", facture.Montant)
		enteteTexte := textproto.MIMEHeader{}
		enteteTexte.Set("Content-Type", "text/plain; charset=UTF-8")
		enteteTexte.Set("Content-Transfer-Encoding", "quoted-printable")
		partieTexte, err := multipartMail.CreatePart(enteteTexte)
		if err != nil {
			log.Print("Préparation du mail impossible : ", err)
			continue
		}
		encoder := quotedprintable.NewWriter(partieTexte)
		if _, err = encoder.Write([]byte(texte.String())); err == nil {
			err = encoder.Close()
		}
		if err != nil {
			log.Print("Préparation du mail impossible : ", err)
			continue
		}
		entetePDF := textproto.MIMEHeader{}
		entetePDF.Set("Content-Type", "application/pdf; name=\"facture.pdf\"")
		entetePDF.Set("Content-Disposition", "attachment; filename=\"facture.pdf\"")
		entetePDF.Set("Content-Transfer-Encoding", "base64")
		partiePDF, err := multipartMail.CreatePart(entetePDF)
		if err != nil {
			log.Print("Préparation de la pièce jointe impossible : ", err)
			continue
		}
		encoded := base64.StdEncoding.EncodeToString(pdf)
		for len(encoded) > 76 {
			fmt.Fprint(partiePDF, encoded[:76], "\r\n")
			encoded = encoded[76:]
		}
		fmt.Fprint(partiePDF, encoded, "\r\n")
		if err := multipartMail.Close(); err != nil {
			log.Print("Préparation du mail impossible : ", err)
			continue
		}
		message := []byte("From: " + from + "\r\nTo: " + user.Email + "\r\nSubject: Votre achat UpcycleConnect\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=\"" + multipartMail.Boundary() + "\"\r\n\r\n" + contenu.String())
		var auth smtp.Auth
		if os.Getenv("SMTP_USER") != "" {
			auth = smtp.PlainAuth("", os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASSWORD"), host)
		}
		if err := envoyerEmail(host, port, from, user.Email, auth, message); err != nil {
			log.Print("Envoi impossible pour la facture ", facture.ID, " : ", err)
			return
		}
		if err := database.DB.Model(&facture).Update("email_envoye", true).Error; err != nil {
			log.Print("Enregistrement de l'envoi impossible pour la facture ", facture.ID, " : ", err)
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
