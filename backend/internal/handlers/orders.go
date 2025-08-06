package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"food-delivery-app/internal/database"
	"food-delivery-app/internal/middleware"
	"food-delivery-app/internal/models"

	"github.com/gorilla/mux"
)

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Start transaction
	tx, err := database.DB.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer func(tx *sql.Tx) {
		err := tx.Rollback()
		if err != nil {
			log.Printf("Error: %v", err)
		}
	}(tx)

	// Get cart items
	rows, err := tx.Query(`
        SELECT c.product_id, c.quantity, p.price 
        FROM cart_items c
        JOIN products p ON c.product_id = p.id
        WHERE c.user_id = $1`, userID)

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

	var orderItems []models.OrderItem
	var totalAmount float64

	for rows.Next() {
		var item models.OrderItem
		err := rows.Scan(&item.ProductID, &item.Quantity, &item.Price)
		if err != nil {
			http.Error(w, "Error scanning cart items", http.StatusInternalServerError)
			return
		}
		orderItems = append(orderItems, item)
		totalAmount += item.Price * float64(item.Quantity)
	}

	if len(orderItems) == 0 {
		http.Error(w, "Cart is empty", http.StatusBadRequest)
		return
	}

	// Create order
	var orderID int
	err = tx.QueryRow(`
        INSERT INTO orders (user_id, total_amount, delivery_address, contact_phone, status) 
        VALUES ($1, $2, $3, $4, 'pending') 
        RETURNING id`,
		userID, totalAmount, req.DeliveryAddress, req.ContactPhone).Scan(&orderID)

	if err != nil {
		http.Error(w, "Error creating order", http.StatusInternalServerError)
		return
	}

	// Insert order items
	for _, item := range orderItems {
		_, err = tx.Exec(`
            INSERT INTO order_items (order_id, product_id, quantity, price) 
            VALUES ($1, $2, $3, $4)`,
			orderID, item.ProductID, item.Quantity, item.Price)

		if err != nil {
			http.Error(w, "Error creating order items", http.StatusInternalServerError)
			return
		}
	}

	// Clear cart
	_, err = tx.Exec("DELETE FROM cart_items WHERE user_id = $1", userID)
	if err != nil {
		http.Error(w, "Error clearing cart", http.StatusInternalServerError)
		return
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		http.Error(w, "Error committing transaction", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(map[string]interface{}{
		"message":  "Order created successfully",
		"order_id": orderID,
	})
	if err != nil {
		return
	}
}

func GetOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	rows, err := database.DB.Query(`
        SELECT id, user_id, total_amount, delivery_address, contact_phone, status, created_at 
        FROM orders 
        WHERE user_id = $1 
        ORDER BY created_at DESC`, userID)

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

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		err := rows.Scan(&order.ID, &order.UserID, &order.TotalAmount, &order.DeliveryAddress,
			&order.ContactPhone, &order.Status, &order.CreatedAt)
		if err != nil {
			http.Error(w, "Error scanning orders", http.StatusInternalServerError)
			return
		}
		orders = append(orders, order)
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(orders)
	if err != nil {
		return
	}
}

func GetOrderDetails(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	orderID, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	// Get order
	var order models.Order
	err = database.DB.QueryRow(`
        SELECT id, user_id, total_amount, delivery_address, contact_phone, status, created_at 
        FROM orders 
        WHERE id = $1 AND user_id = $2`, orderID, userID).
		Scan(&order.ID, &order.UserID, &order.TotalAmount, &order.DeliveryAddress,
			&order.ContactPhone, &order.Status, &order.CreatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Get order items
	rows, err := database.DB.Query(`
        SELECT oi.id, oi.order_id, oi.product_id, oi.quantity, oi.price,
               p.name, p.description, p.image_url, p.supplier_id, p.category_id, p.is_available, p.created_at
        FROM order_items oi
        JOIN products p ON oi.product_id = p.id
        WHERE oi.order_id = $1`, orderID)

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

	var orderItems []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var product models.Product
		err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price,
			&product.Name, &product.Description, &product.ImageURL,
			&product.SupplierID, &product.CategoryID, &product.IsAvailable, &product.CreatedAt)
		if err != nil {
			http.Error(w, "Error scanning order items", http.StatusInternalServerError)
			return
		}
		product.ID = item.ProductID
		product.Price = item.Price
		item.Product = product
		orderItems = append(orderItems, item)
	}

	order.Items = orderItems

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(order)
	if err != nil {
		return
	}
}

func GetMyOrders(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 {
		limit = 10
	}

	orders, total, err := database.GetOrdersByUserIDPaginated(userID, page, limit)
	if err != nil {
		http.Error(w, "Failed to fetch orders", http.StatusInternalServerError)
		return
	}
	err = json.NewEncoder(w).Encode(map[string]interface{}{
		"items": orders,
		"total": total,
	})
	if err != nil {
		return
	}
}
