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
	cfg := config.Load()

	utils.InitJWT(cfg.JWTSecret)

	if err := database.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.RunMigrations(); err != nil {
		log.Printf("Migration error (might be expected if already run): %v", err)
	}

	// Setup routes
	router := mux.NewRouter()

	// Auth
	router.HandleFunc("/api/auth/register", middleware.CORSMiddleware(handlers.Register)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/auth/login", middleware.CORSMiddleware(handlers.Login)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/auth/reset-password/request", middleware.CORSMiddleware(handlers.ForgotPassword)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/auth/reset-password/confirm", middleware.CORSMiddleware(handlers.ResetPassword)).Methods("POST", "OPTIONS")

	// Suppliers
	router.HandleFunc("/api/suppliers", middleware.CORSMiddleware(handlers.GetSuppliers)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/suppliers/{id}", middleware.CORSMiddleware(handlers.GetSupplierByID)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/suppliers/{id}/categories", middleware.CORSMiddleware(handlers.GetSupplierCategories)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/suppliers/{id}/categories/{categoryId}/products", middleware.CORSMiddleware(handlers.GetProductsBySupplierAndCategory)).Methods("GET", "OPTIONS")

	// Categories
	router.HandleFunc("/api/categories", middleware.CORSMiddleware(handlers.GetCategories)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/categories/{id}", middleware.CORSMiddleware(handlers.GetCategoryByID)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/categories/{id}/suppliers", middleware.CORSMiddleware(handlers.GetCategorySuppliers)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/categories/{id}/suppliers/{supplierId}/products", middleware.CORSMiddleware(handlers.GetProductsByCategoryAndSupplier)).Methods("GET", "OPTIONS")

	// Products (search page)
	router.HandleFunc("/api/products", middleware.CORSMiddleware(handlers.GetProducts)).Methods("GET", "OPTIONS")

	// Cart
	router.HandleFunc("/api/cart", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetCart))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/cart", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.AddToCart))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/cart/{productId}", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.RemoveFromCart))).Methods("DELETE", "OPTIONS")

	// Orders
	router.HandleFunc("/api/orders", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetOrders))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/orders", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.CreateOrder))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/orders/{id}", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetOrderDetails))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/orders/me", middleware.CORSMiddleware(middleware.AuthMiddleware(handlers.GetMyOrders))).Methods("GET", "OPTIONS")

	// Health check route
	router.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")

	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))
}
