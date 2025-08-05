package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/models"

	"github.com/gorilla/mux"
)

func GetSuppliers(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
        SELECT id, name, description, address, phone, working_hours, image_url, created_at 
        FROM suppliers ORDER BY name`)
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
