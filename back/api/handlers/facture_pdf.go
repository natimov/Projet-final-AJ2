package handlers

import (
	"context"
	"errors"
	"log"

	"meridian/back/api/models"
	"meridian/back/api/storage"
)

func clePDFFacture(facture models.Facture) string {
	return "facture:" + facture.Numero
}

func obtenirFacturePDF(ctx context.Context, facture models.Facture) ([]byte, error) {
	cle := clePDFFacture(facture)

	if pdf, err := storage.LirePDF(ctx, cle); err == nil && len(pdf) > 0 {
		return pdf, nil
	}

	pdf, err := genererFacturePDF(ctx, facture)
	if err != nil {
		return nil, err
	}

	if err := storage.EnregistrerPDF(ctx, cle, pdf); err != nil && !errors.Is(err, storage.ErrIndisponible) {
		log.Print("Enregistrement du PDF dans MongoDB impossible pour ", cle, " : ", err)
	}

	return pdf, nil
}
