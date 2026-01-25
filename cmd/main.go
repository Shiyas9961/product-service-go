package main

import (
	"log"
	"net/http"

	"github.com/Shiyas9961/product-service-go/internal/config"
	"github.com/Shiyas9961/product-service-go/internal/db"
	"github.com/Shiyas9961/product-service-go/internal/logger"
	"github.com/Shiyas9961/product-service-go/internal/routes"
	"github.com/Shiyas9961/product-service-go/docs" // Import generated docs

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Product Service API
// @version 1.0
// @description Product CRUD service protected by Node Auth Service
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	config.LoadEnv()

	logger.InitDefault()

	docs.SwaggerInfo.BasePath = config.AppConfig.BasePath

	db.ConnectMongo()

	r := routes.SetupRoutes()

	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	logger.Log.Info("Application starting",
		"port", config.AppConfig.Port,
	)
	log.Fatal(http.ListenAndServe(":"+config.AppConfig.Port, r))
}