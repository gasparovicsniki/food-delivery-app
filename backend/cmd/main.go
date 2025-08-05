package main

import (
	"log"
	"net/http"

	"food-delivery-app/internal/config"
	"food-delivery-app/internal/database"
	"food-delivery-app/internal/handlers"
	"food-delivery-app/internal/middleware"
	"food-delivery-app/internal/utils"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize JWT
	utils.InitJWT(cfg.JWTSecret)

	// Connect to database
	err := database.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations
	if err := database.RunMigrations(); err != nil {
		log.Printf("Migration error (might be expected if already run): %v", err)
	}

	// Setup routes
	router := mux.NewRouter()

	// Auth routes
	router.HandleFunc("/api/register", middleware.CORSMiddleware(handlers.Register)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/login", middleware.CORSMiddleware(handlers.Login)).Methods("POST", "OPTIONS")

	// Public routes
	router.HandleFunc("/api/suppliers", middleware.CORSMiddleware(handlers.GetSuppliers)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/suppliers/{id}/categories", middleware.CORSMiddleware(handlers.GetSupplierCategories)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/categories", middleware.CORSMiddleware(handlers.GetCategories)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/categories/{id}/suppliers", middleware.CORSMiddleware(handlers.GetCategorySuppliers)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/products", middleware.CORSMiddleware(handlers.GetProducts)).Methods("GET", "OPTIONS")

	// Protected routes
	router.HandleFunc("/api/cart", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetCart))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/cart", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.AddToCart))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/cart/{productId}", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.RemoveFromCart))).Methods("DELETE", "OPTIONS")
	router.HandleFunc("/api/orders", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetOrders))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/orders", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.CreateOrder))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/orders/{id}", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetOrderDetails))).Methods("GET", "OPTIONS")

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))
}
