package handlers

import (
	_ "database/sql"
	"encoding/json"
	"food-delivery-app/internal/database"
	_ "food-delivery-app/internal/models"
	_ "food-delivery-app/internal/utils"
	"log"
	_ "log"
	"net/http"
	"strconv"
	_ "time"

	"github.com/gorilla/mux"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	products, total, err := database.GetFilteredProductsPaginated(
		query.Get("supplier_id"),
		query.Get("category_id"),
		query.Get("supplier_type"),
		query.Get("search"),
		query.Get("open_now") == "1",
		page,
		limit,
	)
	if err != nil {
		log.Printf(" Failed to fetch products: %v", err)
		http.Error(w, "Failed to fetch products", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(map[string]interface{}{
		"items": products,
		"total": total,
	})
	if err != nil {
		return
	}
}

func GetProductsBySupplierAndCategory(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	supplierID, err1 := strconv.Atoi(params["id"])
	categoryID, err2 := strconv.Atoi(params["categoryId"])
	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid supplier or category ID", http.StatusBadRequest)
		return
	}
	products, err := database.GetProductsBySupplierAndCategory(supplierID, categoryID)
	if err != nil {
		http.Error(w, "Failed to fetch products", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(products)
	if err != nil {
		return
	}
}

func GetProductsByCategoryAndSupplier(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	categoryID, err1 := strconv.Atoi(params["id"])
	supplierID, err2 := strconv.Atoi(params["supplierId"])
	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid category or supplier ID", http.StatusBadRequest)
		return
	}
	products, err := database.GetProductsBySupplierAndCategory(supplierID, categoryID)
	if err != nil {
		http.Error(w, "Failed to fetch products", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(products)
	if err != nil {
		return
	}
}
