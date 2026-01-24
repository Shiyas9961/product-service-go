package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/Shiyas9961/product-service-go/internal/db"
	"github.com/Shiyas9961/product-service-go/internal/models"
	"github.com/Shiyas9961/product-service-go/internal/logger"

	"go.mongodb.org/mongo-driver/bson"
)

//CreateProduct godoc
// @Summary Create a new product
// @Description Create a new product
// @Tags Products
// @Accept json
// @Security BearerAuth
// @Produce json
// @Param product body models.Product true "Product object"
// @Success 200 {object} models.Product
// @Failure 401 {string} string "Unauthorized"
// @Router /api/products [post]
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Product
	json.NewDecoder(r.Body).Decode(&product)
	
	_, err := db.ProductCollection.InsertOne(context.TODO(), product)
	if err != nil {
		logger.Log.Error("Failed to create product", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

//GetProducts godoc
// @Summary Get all products
// @Description Get all products
// @Tags Products
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Product
// @Failure 401 {string} string "Unauthorized"
// @Router /api/products [get]
func GetProducts(w http.ResponseWriter, r *http.Request) {
	cursor, err := db.ProductCollection.Find(context.TODO(), bson.M{})
	if err != nil {
		logger.Log.Error("Failed to get products", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var products []models.Product
	cursor.All(context.TODO(), &products)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}