package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/middleware"
	"food-delivery-app/internal/models"

	"github.com/gorilla/mux"
)

func AddToCart(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.AddToCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var existingQuantity int
	err := database.DB.QueryRow(`
        SELECT quantity FROM cart_items
        WHERE user_id = $1 AND product_id = $2`, userID, req.ProductID).Scan(&existingQuantity)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = database.DB.Exec(`
            INSERT INTO cart_items (user_id, product_id, quantity) 
            VALUES ($1, $2, $3)`,
			userID, req.ProductID, req.Quantity)
	case err != nil:
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	default:
		_, err = database.DB.Exec(`
            UPDATE cart_items SET quantity = $1 
            WHERE user_id = $2 AND product_id = $3`,
			existingQuantity+req.Quantity, userID, req.ProductID)
	}

	if err != nil {
		http.Error(w, "Error updating cart", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Item added to cart"})
}

func RemoveFromCart(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	productID, err := strconv.Atoi(vars["productId"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec(`
        DELETE FROM cart_items 
        WHERE user_id = $1 AND product_id = $2`, userID, productID)

	if err != nil {
		http.Error(w, "Error removing from cart", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(map[string]string{"message": "Item removed from cart"})
	if err != nil {
		return
	}
}

func GetCart(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := database.DB.Query(`
        SELECT c.id, c.user_id, c.product_id, c.quantity, c.created_at,
               p.name, p.description, p.price, p.image_url, p.supplier_id, p.category_id, p.is_available, p.created_at
        FROM cart_items c
        JOIN products p ON c.product_id = p.id
        WHERE c.user_id = $1
        ORDER BY c.created_at DESC`, userID)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var cartItems []models.CartItem
	for rows.Next() {
		var item models.CartItem
		var product models.Product
		err := rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.Quantity, &item.CreatedAt,
			&product.Name, &product.Description, &product.Price, &product.ImageURL,
			&product.SupplierID, &product.CategoryID, &product.IsAvailable, &product.CreatedAt)
		if err != nil {
			http.Error(w, "Error scanning cart items", http.StatusInternalServerError)
			return
		}
		product.ID = item.ProductID
		item.Product = product
		cartItems = append(cartItems, item)
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(cartItems)
	if err != nil {
		return
	}
}
