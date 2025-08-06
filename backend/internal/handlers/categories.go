package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/models"

	"github.com/gorilla/mux"
)

func GetCategories(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}
	categories, total, err := database.GetAllCategoriesPaginated(page, limit)
	if err != nil {
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(map[string]interface{}{
		"items": categories,
		"total": total,
	})
	if err != nil {
		return
	}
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
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Printf("Error closing rows: %v", err)
		}
	}(rows)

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
	err = json.NewEncoder(w).Encode(suppliers)
	if err != nil {
		return
	}
}

func GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	category, err := database.GetCategoryByID(id)
	if err != nil {
		http.Error(w, "Category not found", http.StatusNotFound)
		return
	}

	err = json.NewEncoder(w).Encode(category)
	if err != nil {
		return
	}
}
