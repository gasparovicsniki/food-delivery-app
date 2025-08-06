package handlers

import (
	"database/sql"
	"encoding/json"
	"food-delivery-app/internal/database"
	"food-delivery-app/internal/models"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func GetSuppliers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}
	suppliers, total, err := database.GetAllSuppliersPaginated(page, limit)
	if err != nil {
		http.Error(w, "Failed to fetch suppliers", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(map[string]interface{}{
		"items": suppliers,
		"total": total,
	})
	if err != nil {
		return
	}
}

func GetSupplierCategories(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	supplierID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid supplier ID", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
        SELECT DISTINCT c.id, c.name, c.description, c.image_url 
        FROM categories c 
        JOIN products p ON c.id = p.category_id 
        WHERE p.supplier_id = $1 
        ORDER BY c.name`, supplierID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Printf("Error: %v", err)
		}
	}(rows)

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(&category.ID, &category.Name, &category.Description, &category.ImageURL)
		if err != nil {
			http.Error(w, "Error scanning categories", http.StatusInternalServerError)
			return
		}
		categories = append(categories, category)
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(categories)
	if err != nil {
		return
	}
}

func GetSupplierByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid supplier ID", http.StatusBadRequest)
		return
	}
	supplier, err := database.GetSupplierByID(id)
	if err != nil {
		http.Error(w, "Supplier not found", http.StatusNotFound)
		return
	}
	err = json.NewEncoder(w).Encode(supplier)
	if err != nil {
		return
	}
}
