package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"stockbizvault/database"
	"stockbizvault/models"
)

// ValidateProduct checks whether product information is correct.
func ValidateProduct(product models.Product) string {

	if strings.TrimSpace(product.Name) == "" {
		return "Product name is required"
	}

	if strings.TrimSpace(product.Category) == "" {
		return "Product category is required"
	}

	if product.PurchasePrice < 0 {
		return "Purchase price cannot be negative"
	}

	if product.SellingPrice < 0 {
		return "Selling price cannot be negative"
	}

	if product.Quantity < 0 {
		return "Quantity cannot be negative"
	}

	if product.MinimumStock < 0 {
		return "Minimum stock cannot be negative"
	}

	if product.SellingPrice < product.PurchasePrice {
		return "Selling price cannot be less than purchase price"
	}

	return ""
}

// GetProducts returns all products from PostgreSQL.
func GetProducts(w http.ResponseWriter, r *http.Request) {

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT
			id,
			name,
			COALESCE(brand, ''),
			category,
			COALESCE(sku, ''),
			COALESCE(barcode, ''),
			COALESCE(unit, ''),
			COALESCE(size, ''),
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			COALESCE(TO_CHAR(expiry_date, 'YYYY-MM-DD'), ''),
			COALESCE(supplier, '')
		FROM products
		ORDER BY id`,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get products",
			http.StatusInternalServerError,
		)
		return
	}

	defer rows.Close()

	products := make([]models.Product, 0)

	for rows.Next() {

		var product models.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Brand,
			&product.Category,
			&product.SKU,
			&product.Barcode,
			&product.Unit,
			&product.Size,
			&product.PurchasePrice,
			&product.SellingPrice,
			&product.Quantity,
			&product.MinimumStock,
			&product.ExpiryDate,
			&product.Supplier,
		)

		if err != nil {
			http.Error(
				w,
				"Failed to read products",
				http.StatusInternalServerError,
			)
			return
		}

		products = append(products, product)
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(products)
}

// AddProduct adds a new product to PostgreSQL.
func AddProduct(w http.ResponseWriter, r *http.Request) {

	var newProduct models.Product

	err := json.NewDecoder(r.Body).Decode(&newProduct)

	if err != nil {
		http.Error(
			w,
			"Invalid product data",
			http.StatusBadRequest,
		)
		return
	}

	validationError := ValidateProduct(newProduct)

	if validationError != "" {
		http.Error(
			w,
			validationError,
			http.StatusBadRequest,
		)
		return
	}

	err = database.DB.QueryRow(
		r.Context(),
		`INSERT INTO products (
			name,
			brand,
			category,
			sku,
			barcode,
			unit,
			size,
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			expiry_date,
			supplier
		)
		VALUES (
			$1,
			$2,
			$3,
			NULLIF($4, ''),
			NULLIF($5, ''),
			$6,
			$7,
			$8,
			$9,
			$10,
			$11,
			NULLIF($12, '')::date,
			$13
		)
		RETURNING id`,
		newProduct.Name,
		newProduct.Brand,
		newProduct.Category,
		newProduct.SKU,
		newProduct.Barcode,
		newProduct.Unit,
		newProduct.Size,
		newProduct.PurchasePrice,
		newProduct.SellingPrice,
		newProduct.Quantity,
		newProduct.MinimumStock,
		newProduct.ExpiryDate,
		newProduct.Supplier,
	).Scan(&newProduct.ID)

	if err != nil {
		http.Error(
			w,
			"Failed to save product",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(newProduct)
}

// UpdateProduct updates an existing product in PostgreSQL.
func UpdateProduct(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	var updatedProduct models.Product

	err = json.NewDecoder(r.Body).Decode(&updatedProduct)

	if err != nil {
		http.Error(
			w,
			"Invalid product data",
			http.StatusBadRequest,
		)
		return
	}

	validationError := ValidateProduct(updatedProduct)

	if validationError != "" {
		http.Error(
			w,
			validationError,
			http.StatusBadRequest,
		)
		return
	}

	result, err := database.DB.Exec(
		r.Context(),
		`UPDATE products
		SET
			name = $1,
			brand = $2,
			category = $3,
			sku = NULLIF($4, ''),
			barcode = NULLIF($5, ''),
			unit = $6,
			size = $7,
			purchase_price = $8,
			selling_price = $9,
			quantity = $10,
			minimum_stock = $11,
			expiry_date = NULLIF($12, '')::date,
			supplier = $13
		WHERE id = $14`,
		updatedProduct.Name,
		updatedProduct.Brand,
		updatedProduct.Category,
		updatedProduct.SKU,
		updatedProduct.Barcode,
		updatedProduct.Unit,
		updatedProduct.Size,
		updatedProduct.PurchasePrice,
		updatedProduct.SellingPrice,
		updatedProduct.Quantity,
		updatedProduct.MinimumStock,
		updatedProduct.ExpiryDate,
		updatedProduct.Supplier,
		id,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to update product",
			http.StatusInternalServerError,
		)
		return
	}

	if result.RowsAffected() == 0 {
		http.Error(
			w,
			"Product not found",
			http.StatusNotFound,
		)
		return
	}

	updatedProduct.ID = id

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(updatedProduct)
}

// DeleteProduct deletes a product from PostgreSQL.
func DeleteProduct(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	result, err := database.DB.Exec(
		r.Context(),
		`DELETE FROM products WHERE id = $1`,
		id,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to delete product",
			http.StatusInternalServerError,
		)
		return
	}

	if result.RowsAffected() == 0 {
		http.Error(
			w,
			"Product not found",
			http.StatusNotFound,
		)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetProduct returns one product by ID.
func GetProduct(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	var product models.Product

	err = database.DB.QueryRow(
		r.Context(),
		`SELECT
			id,
			name,
			COALESCE(brand, ''),
			category,
			COALESCE(sku, ''),
			COALESCE(barcode, ''),
			COALESCE(unit, ''),
			COALESCE(size, ''),
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			COALESCE(TO_CHAR(expiry_date, 'YYYY-MM-DD'), ''),
			COALESCE(supplier, '')
		FROM products
		WHERE id = $1`,
		id,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Brand,
		&product.Category,
		&product.SKU,
		&product.Barcode,
		&product.Unit,
		&product.Size,
		&product.PurchasePrice,
		&product.SellingPrice,
		&product.Quantity,
		&product.MinimumStock,
		&product.ExpiryDate,
		&product.Supplier,
	)

	if err != nil {
		http.Error(
			w,
			"Product not found",
			http.StatusNotFound,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(product)
}

// SearchProducts searches PostgreSQL for products.
func SearchProducts(w http.ResponseWriter, r *http.Request) {

	query := strings.TrimSpace(
		r.URL.Query().Get("q"),
	)

	if query == "" {
		http.Error(
			w,
			"Search query is required",
			http.StatusBadRequest,
		)
		return
	}

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT
			id,
			name,
			COALESCE(brand, ''),
			category,
			COALESCE(sku, ''),
			COALESCE(barcode, ''),
			COALESCE(unit, ''),
			COALESCE(size, ''),
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			COALESCE(TO_CHAR(expiry_date, 'YYYY-MM-DD'), ''),
			COALESCE(supplier, '')
		FROM products
		WHERE
			name ILIKE '%' || $1 || '%'
			OR brand ILIKE '%' || $1 || '%'
			OR sku ILIKE '%' || $1 || '%'
			OR barcode ILIKE '%' || $1 || '%'
			OR category ILIKE '%' || $1 || '%'
			OR size ILIKE '%' || $1 || '%'
		ORDER BY id`,
		query,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to search products",
			http.StatusInternalServerError,
		)
		return
	}

	defer rows.Close()

	results := make([]models.Product, 0)

	for rows.Next() {

		var product models.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Brand,
			&product.Category,
			&product.SKU,
			&product.Barcode,
			&product.Unit,
			&product.Size,
			&product.PurchasePrice,
			&product.SellingPrice,
			&product.Quantity,
			&product.MinimumStock,
			&product.ExpiryDate,
			&product.Supplier,
		)

		if err != nil {
			http.Error(
				w,
				"Failed to read search results",
				http.StatusInternalServerError,
			)
			return
		}

		results = append(results, product)
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(results)
}

// GetLowStockProducts returns products at or below minimum stock.
func GetLowStockProducts(w http.ResponseWriter, r *http.Request) {

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT
			id,
			name,
			COALESCE(brand, ''),
			category,
			COALESCE(sku, ''),
			COALESCE(barcode, ''),
			COALESCE(unit, ''),
			COALESCE(size, ''),
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			COALESCE(TO_CHAR(expiry_date, 'YYYY-MM-DD'), ''),
			COALESCE(supplier, '')
		FROM products
		WHERE quantity <= minimum_stock
		ORDER BY id`,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get low stock products",
			http.StatusInternalServerError,
		)
		return
	}

	defer rows.Close()

	lowStockProducts := make([]models.Product, 0)

	for rows.Next() {

		var product models.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Brand,
			&product.Category,
			&product.SKU,
			&product.Barcode,
			&product.Unit,
			&product.Size,
			&product.PurchasePrice,
			&product.SellingPrice,
			&product.Quantity,
			&product.MinimumStock,
			&product.ExpiryDate,
			&product.Supplier,
		)

		if err != nil {
			http.Error(
				w,
				"Failed to read low stock products",
				http.StatusInternalServerError,
			)
			return
		}

		lowStockProducts = append(
			lowStockProducts,
			product,
		)
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(lowStockProducts)
}

// StockIn adds new stock and records the movement.
func StockIn(w http.ResponseWriter, r *http.Request) {

	path := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	idText := strings.TrimSuffix(
		path,
		"/stock-in",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	var stockRequest models.StockRequest

	err = json.NewDecoder(r.Body).Decode(&stockRequest)

	if err != nil {
		http.Error(
			w,
			"Invalid stock data",
			http.StatusBadRequest,
		)
		return
	}

	if stockRequest.Quantity <= 0 {
		http.Error(
			w,
			"Stock quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	tx, err := database.DB.Begin(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to start stock transaction",
			http.StatusInternalServerError,
		)
		return
	}

	defer tx.Rollback(r.Context())

	var previousStock int

	err = tx.QueryRow(
		r.Context(),
		`SELECT quantity
		FROM products
		WHERE id = $1
		FOR UPDATE`,
		id,
	).Scan(&previousStock)

	if err != nil {
		http.Error(
			w,
			"Product not found",
			http.StatusNotFound,
		)
		return
	}

	newStock := previousStock + stockRequest.Quantity

	_, err = tx.Exec(
		r.Context(),
		`UPDATE products
		SET quantity = $1
		WHERE id = $2`,
		newStock,
		id,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to update stock",
			http.StatusInternalServerError,
		)
		return
	}

	reason := strings.TrimSpace(stockRequest.Reason)

if reason == "" {
    reason = "New stock received"
}

_, err = tx.Exec(
    r.Context(),
    `INSERT INTO stock_movements (
        product_id,
        type,
        quantity,
        previous_stock,
        new_stock,
        reason
    )
    VALUES ($1, 'stock-in', $2, $3, $4, $5)`,
    id,
    stockRequest.Quantity,
    previousStock,
    newStock,
    reason,
)

	if err != nil {
		http.Error(
			w,
			"Failed to record stock movement",
			http.StatusInternalServerError,
		)
		return
	}

	err = tx.Commit(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to complete stock transaction",
			http.StatusInternalServerError,
		)
		return
	}

	var product models.Product

	err = database.DB.QueryRow(
		r.Context(),
		`SELECT
			id,
			name,
			COALESCE(brand, ''),
			category,
			COALESCE(sku, ''),
			COALESCE(barcode, ''),
			COALESCE(unit, ''),
			COALESCE(size, ''),
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			COALESCE(TO_CHAR(expiry_date, 'YYYY-MM-DD'), ''),
			COALESCE(supplier, '')
		FROM products
		WHERE id = $1`,
		id,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Brand,
		&product.Category,
		&product.SKU,
		&product.Barcode,
		&product.Unit,
		&product.Size,
		&product.PurchasePrice,
		&product.SellingPrice,
		&product.Quantity,
		&product.MinimumStock,
		&product.ExpiryDate,
		&product.Supplier,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get updated product",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(product)
}

// StockOut removes stock and records the movement.
func StockOut(w http.ResponseWriter, r *http.Request) {

	path := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	idText := strings.TrimSuffix(
		path,
		"/stock-out",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	var stockRequest models.StockRequest

	err = json.NewDecoder(r.Body).Decode(&stockRequest)

	if err != nil {
		http.Error(
			w,
			"Invalid stock data",
			http.StatusBadRequest,
		)
		return
	}

	if stockRequest.Quantity <= 0 {
		http.Error(
			w,
			"Stock quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	tx, err := database.DB.Begin(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to start stock transaction",
			http.StatusInternalServerError,
		)
		return
	}

	defer tx.Rollback(r.Context())

	var previousStock int

	err = tx.QueryRow(
		r.Context(),
		`SELECT quantity
		FROM products
		WHERE id = $1
		FOR UPDATE`,
		id,
	).Scan(&previousStock)

	if err != nil {
		http.Error(
			w,
			"Product not found",
			http.StatusNotFound,
		)
		return
	}

	if stockRequest.Quantity > previousStock {
		http.Error(
			w,
			"Insufficient stock",
			http.StatusBadRequest,
		)
		return
	}

	newStock := previousStock - stockRequest.Quantity

	_, err = tx.Exec(
		r.Context(),
		`UPDATE products
		SET quantity = $1
		WHERE id = $2`,
		newStock,
		id,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to update stock",
			http.StatusInternalServerError,
		)
		return
	}

	_, err = tx.Exec(
		r.Context(),
		`INSERT INTO stock_movements (
			product_id,
			type,
			quantity,
			previous_stock,
			new_stock,
			reason
		)
		VALUES ($1, 'stock-out', $2, $3, $4, $5)`,
		id,
		stockRequest.Quantity,
		previousStock,
		newStock,
		strings.TrimSpace(stockRequest.Reason),
	)

	if err != nil {
		http.Error(
			w,
			"Failed to record stock movement",
			http.StatusInternalServerError,
		)
		return
	}

	err = tx.Commit(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to complete stock transaction",
			http.StatusInternalServerError,
		)
		return
	}

	var product models.Product

	err = database.DB.QueryRow(
		r.Context(),
		`SELECT
			id,
			name,
			COALESCE(brand, ''),
			category,
			COALESCE(sku, ''),
			COALESCE(barcode, ''),
			COALESCE(unit, ''),
			COALESCE(size, ''),
			purchase_price,
			selling_price,
			quantity,
			minimum_stock,
			COALESCE(TO_CHAR(expiry_date, 'YYYY-MM-DD'), ''),
			COALESCE(supplier, '')
		FROM products
		WHERE id = $1`,
		id,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Brand,
		&product.Category,
		&product.SKU,
		&product.Barcode,
		&product.Unit,
		&product.Size,
		&product.PurchasePrice,
		&product.SellingPrice,
		&product.Quantity,
		&product.MinimumStock,
		&product.ExpiryDate,
		&product.Supplier,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get updated product",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(product)
}

// GetStockMovements returns stock movement history for a product.

func GetStockMovements(w http.ResponseWriter, r *http.Request) {

	path := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	idText := strings.TrimSuffix(
		path,
		"/stock-movements",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT
			id,
			product_id,
			type,
			quantity,
			previous_stock,
			new_stock,
			COALESCE(reason, ''),
			created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC`,
		id,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get stock movements",
			http.StatusInternalServerError,
		)
		return
	}

	defer rows.Close()

	movements := make([]models.StockMovement, 0)

	for rows.Next() {

		var movement models.StockMovement

		err := rows.Scan(
			&movement.ID,
			&movement.ProductID,
			&movement.Type,
			&movement.Quantity,
			&movement.PreviousStock,
			&movement.NewStock,
			&movement.Reason,
			&movement.CreatedAt,
		)

		if err != nil {
			http.Error(
				w,
				"Failed to read stock movements",
				http.StatusInternalServerError,
			)
			return
		}

		movements = append(
			movements,
			movement,
		)
	}

	if err := rows.Err(); err != nil {
		http.Error(
			w,
			"Failed to read stock movements",
			http.StatusInternalServerError,
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(movements)
}
