package storage

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var ErrIndisponible = errors.New("stockage des PDF indisponible")

var collection *mongo.Collection

type DocumentPDF struct {
	ID      string    `bson:"_id"`
	Contenu []byte    `bson:"contenu"`
	Taille  int       `bson:"taille"`
	CreeLe  time.Time `bson:"cree_le"`
}

func Connect() {
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		log.Print("MONGO_URI absent : les PDF ne seront pas stockés")
		return
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetServerSelectionTimeout(5 * time.Second))
	if err != nil {
		log.Print("Connexion MongoDB impossible : ", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		log.Print("MongoDB injoignable : ", err)
		return
	}

	base := os.Getenv("MONGO_DATABASE")
	if base == "" {
		base = "meridian"
	}

	collection = client.Database(base).Collection("documents_pdf")
	log.Print("MongoDB connecté : stockage des PDF actif sur la base ", base)
}

func Disponible() bool {
	return collection != nil
}

func EnregistrerPDF(ctx context.Context, id string, contenu []byte) error {
	if collection == nil {
		return ErrIndisponible
	}

	document := DocumentPDF{
		ID:      id,
		Contenu: contenu,
		Taille:  len(contenu),
		CreeLe:  time.Now().UTC(),
	}

	_, err := collection.ReplaceOne(ctx, bson.M{"_id": id}, document, options.Replace().SetUpsert(true))
	return err
}

func LirePDF(ctx context.Context, id string) ([]byte, error) {
	if collection == nil {
		return nil, ErrIndisponible
	}

	var document DocumentPDF
	if err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&document); err != nil {
		return nil, err
	}

	return document.Contenu, nil
}
