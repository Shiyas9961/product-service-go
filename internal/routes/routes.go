package routes

import (
	"net/http"

	"github.com/Shiyas9961/product-service-go/internal/handlers"
	"github.com/Shiyas9961/product-service-go/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	api := r.PathPrefix("/api/products").Subrouter()
	api.Use(middleware.RequestLogger)
	api.Use(middleware.AuthMiddleware)

	api.HandleFunc("", handlers.CreateProduct).Methods("POST")
	api.HandleFunc("", handlers.GetProducts).Methods("GET")

	return r
}