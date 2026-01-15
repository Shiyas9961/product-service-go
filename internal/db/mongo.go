package db

import (
	"context"
	"log"
	"time"

	"github.com/Shiyas9961/product-service-go/internal/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client
var ProductCollection *mongo.Collection

func ConnectMongo() {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(config.AppConfig.MongoURI))
	if err != nil {
		log.Fatal("Failed to connect to mongo", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("MongoDB connection failed:", err)
	}

	Client = client
	ProductCollection = client.Database(config.AppConfig.MongoDBName).Collection(config.AppConfig.MongoCollectionName)

	log.Println("MongoDB connected successfully")
}