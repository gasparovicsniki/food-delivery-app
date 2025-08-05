package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/models"

	"github.com/gorilla/mux"
)

func GetCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
        SELECT id, name, description, image_url 
        FROM categories ORDER BY name`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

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
	json.NewEncoder(w).Encode(categories)
}

func GetCategorySuppliers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	categoryID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
        SELECT DISTINCT s.id, s.name, s.description, s.address, s.phone, s.working_hours, s.image_url, s.created_at 
        FROM suppliers s 
        JOIN products p ON s.id = p.supplier_id 
        WHERE p.category_id = $1 
        ORDER BY s.name`, categoryID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var suppliers []models.Supplier
	for rows.Next() {
		var supplier models.Supplier
		err := rows.Scan(&supplier.ID, &supplier.Name, &supplier.Description, &supplier.Address,
			&supplier.Phone, &supplier.WorkingHours, &supplier.ImageURL, &supplier.CreatedAt)
		if err != nil {
			http.Error(w, "Error scanning suppliers", http.StatusInternalServerError)
			return
		}
		suppliers = append(suppliers, supplier)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(suppliers)
}
