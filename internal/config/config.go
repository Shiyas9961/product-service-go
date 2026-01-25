package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	MongoURI string
	MongoDBName string
	MongoCollectionName string
	AuthServiceURL string
	BasePath string
}

var AppConfig Config

func LoadEnv() {
	godotenv.Load()

	AppConfig = Config{
		Port: os.Getenv("PORT"),
		MongoURI: os.Getenv("MONGO_URI"),
		MongoDBName: os.Getenv("MONGO_DB_NAME"),
		MongoCollectionName: os.Getenv("MONGO_COLLECTION_NAME"),
		AuthServiceURL: os.Getenv("AUTH_SERVICE_URL"),
		BasePath: os.Getenv("BASE_PATH"),
	}

	if AppConfig.MongoURI == "" || AppConfig.AuthServiceURL == "" {
		log.Fatal("Missing required environment variables")
	}
}