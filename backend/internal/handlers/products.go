package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/models"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	supplierID := r.URL.Query().Get("supplier_id")
	categoryID := r.URL.Query().Get("category_id")
	search := r.URL.Query().Get("search")

	query := `
        SELECT p.id, p.name, p.description, p.price, p.image_url, p.supplier_id, p.category_id, p.is_available, p.created_at
        FROM products p 
        WHERE p.is_available = true`
	args := []interface{}{}
	argCount := 0

	if supplierID != "" {
		argCount++
		query += " AND p.supplier_id = $" + strconv.Itoa(argCount)
		if id, err := strconv.Atoi(supplierID); err == nil {
			args = append(args, id)
		}
	}

	if categoryID != "" {
		argCount++
		query += " AND p.category_id = $" + strconv.Itoa(argCount)
		if id, err := strconv.Atoi(categoryID); err == nil {
			args = append(args, id)
		}
	}

	if search != "" {
		argCount++
		query += " AND (p.name ILIKE $" + strconv.Itoa(argCount) + " OR p.description ILIKE $" + strconv.Itoa(argCount) + ")"
		args = append(args, "%"+search+"%")
	}

	query += " ORDER BY p.name"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price,
			&product.ImageURL, &product.SupplierID, &product.CategoryID, &product.IsAvailable, &product.CreatedAt)
		if err != nil {
			http.Error(w, "Error scanning products", http.StatusInternalServerError)
			return
		}
		products = append(products, product)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}
