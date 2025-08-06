package database

import (
	"database/sql"
	"fmt"
	"food-delivery-app/internal/models"
	"food-delivery-app/internal/utils"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect(host, port, user, password, dbname string) error {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var err error
	DB, err = sql.Open("postgres", psqlInfo)
	if err != nil {
		return err
	}
	return DB.Ping()
}

func RunMigrations() error {
	migrationsDir := filepath.Join("internal", "database", "migrations")
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, filepath.Join(migrationsDir, e.Name()))
		}
	}
	sort.Strings(files)

	for _, f := range files {
		buf, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		sqlText := string(buf)
		if strings.TrimSpace(sqlText) == "" {
			continue
		}
		if _, err := DB.Exec(sqlText); err != nil {
			log.Printf("Migration %s: %v (continuing)", filepath.Base(f), err)
		} else {
			log.Printf("Migration applied: %s", filepath.Base(f))
		}
	}
	return nil
}

func GetFilteredProductsPaginated(
	supplierID, categoryID, supplierType, search string,
	openNow bool, page, limit int,
) ([]models.Product, int, error) {
	query := `
		SELECT p.id, p.name, p.description, p.price,
		       COALESCE(p.image_url, '') AS image_url,
		       p.supplier_id, p.category_id,
		       p.is_available, p.created_at, s.working_hours
		FROM products p
		JOIN suppliers s ON s.id = p.supplier_id
		WHERE p.is_available = true`

	var args []interface{}
	argCount := 0
	var conditions []string

	if supplierID != "" {
		argCount++
		conditions = append(conditions, "p.supplier_id = $"+strconv.Itoa(argCount))
		args = append(args, supplierID)
	}
	if categoryID != "" {
		argCount++
		conditions = append(conditions, "p.category_id = $"+strconv.Itoa(argCount))
		args = append(args, categoryID)
	}
	if supplierType != "" {
		argCount++
		conditions = append(conditions, "LOWER(s.type) = LOWER($"+strconv.Itoa(argCount)+")")
		args = append(args, supplierType)
	}
	if search != "" {
		argCount++
		conditions = append(conditions, "(p.name LIKE $"+strconv.Itoa(argCount)+" OR p.description LIKE $"+strconv.Itoa(argCount)+")")
		args = append(args, "%"+search+"%")
	}

	if len(conditions) > 0 {
		query += " AND " + strings.Join(conditions, " AND ")
	}

	offset := (page - 1) * limit
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)

	log.Printf("Executing query: %s", query)
	log.Printf("Args: %v", args)

	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("query execution failed: %v", err)
	}
	defer func(rows *sql.Rows) {
		if err := rows.Close(); err != nil {
			log.Printf("Error closing rows: %v", err)
		}
	}(rows)

	var products []models.Product
	now := time.Now()

	for rows.Next() {
		var p models.Product
		var workingHours string

		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL,
			&p.SupplierID, &p.CategoryID, &p.IsAvailable, &p.CreatedAt, &workingHours)
		if err != nil {
			log.Printf("Scan error: %v", err)
			return nil, 0, fmt.Errorf("row scan failed: %v", err)
		}

		if openNow && !utils.IsOpenNow(workingHours, now) {
			continue
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("row iteration failed: %v", err)
	}

	countQuery := `
		SELECT COUNT(*)
		FROM products p
		JOIN suppliers s ON s.id = p.supplier_id
		WHERE p.is_available = true`

	if len(conditions) > 0 {
		countQuery += " AND " + strings.Join(conditions, " AND ")
	}

	var total int
	err = DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count query failed: %v", err)
	}

	return products, total, nil
}

func GetAllCategoriesPaginated(page, limit int) ([]models.Category, int, error) {
	offset := (page - 1) * limit
	rows, err := DB.Query(`SELECT id, name, description FROM categories ORDER BY name LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Printf("Error closing rows: %v", err)
		}
	}(rows)

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Description); err != nil {
			return nil, 0, err
		}
		categories = append(categories, c)
	}

	var total int
	err = DB.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}

func GetCategoryByID(id int) (models.Category, error) {
	var c models.Category
	err := DB.QueryRow(`SELECT id, name, description FROM categories WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.Description)
	return c, err
}

func GetOrdersByUserIDPaginated(userID, page, limit int) ([]models.Order, int, error) {
	offset := (page - 1) * limit
	rows, err := DB.Query(`SELECT id, user_id, total_amount, status FROM orders WHERE user_id = $1 ORDER BY id DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Printf("Error closing rows: %v", err)
		}
	}(rows)

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalAmount, &o.Status); err != nil {
			return nil, 0, err
		}
		orders = append(orders, o)
	}

	var total int
	err = DB.QueryRow(`SELECT COUNT(*) FROM orders WHERE user_id = $1`, userID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func GetProductsBySupplierAndCategory(supplierID, categoryID int) ([]models.Product, error) {
	rows, err := DB.Query(`
		SELECT id, name, description, COALESCE(image_url, '') AS image_url, supplier_id, category_id, is_available, created_at
		FROM products
		WHERE supplier_id = $1 AND category_id = $2`, supplierID, categoryID)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Printf("Row close error: %v", err)
		}
	}(rows)

	var products []models.Product
	for rows.Next() {
		var p models.Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL,
			&p.SupplierID, &p.CategoryID, &p.IsAvailable, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func GetAllSuppliersPaginated(page, limit int) ([]models.Supplier, int, error) {
	offset := (page - 1) * limit
	rows, err := DB.Query(`SELECT id, name, description, address, phone, working_hours FROM suppliers ORDER BY name LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Printf("Row close error: %v", err)
		}
	}(rows)

	var suppliers []models.Supplier
	for rows.Next() {
		var s models.Supplier
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &s.Address, &s.Phone, &s.WorkingHours); err != nil {
			return nil, 0, err
		}
		suppliers = append(suppliers, s)
	}

	var total int
	err = DB.QueryRow(`SELECT COUNT(*) FROM suppliers`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return suppliers, total, nil
}

func GetSupplierByID(id int) (models.Supplier, error) {
	var s models.Supplier
	err := DB.QueryRow(`SELECT id, name, description, address, phone, working_hours FROM suppliers WHERE id = $1`, id).
		Scan(&s.ID, &s.Name, &s.Description, &s.Address, &s.Phone, &s.WorkingHours)
	return s, err
}
