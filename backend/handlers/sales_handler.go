package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"stockbizvault/database"
	"stockbizvault/models"
)

// CreateSale creates a simple sale and reduces product stock.
func CreateSale(w http.ResponseWriter, r *http.Request) {

	var saleRequest models.SaleRequest

	err := json.NewDecoder(r.Body).Decode(&saleRequest)

	if err != nil {
		http.Error(
			w,
			"Invalid sale data",
			http.StatusBadRequest,
		)
		return
	}

	if saleRequest.ProductID <= 0 {
		http.Error(
			w,
			"Product ID must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	if saleRequest.Quantity <= 0 {
		http.Error(
			w,
			"Sale quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	// Start a database transaction.
	tx, err := database.DB.Begin(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to start sale transaction",
			http.StatusInternalServerError,
		)
		return
	}

	defer tx.Rollback(r.Context())

	// Get the product and lock its row.
	var product models.Product

	err = tx.QueryRow(
		r.Context(),
		`SELECT
			id,
			name,
			selling_price,
			purchase_price,
			quantity
		FROM products
		WHERE id = $1
		FOR UPDATE`,
		saleRequest.ProductID,
	).Scan(
		&product.ID,
		&product.Name,
		&product.SellingPrice,
		&product.PurchasePrice,
		&product.Quantity,
	)

	if err != nil {
		http.Error(
			w,
			"Product not found",
			http.StatusNotFound,
		)
		return
	}

	// Check available stock.
	if saleRequest.Quantity > product.Quantity {
		http.Error(
			w,
			"Insufficient stock",
			http.StatusBadRequest,
		)
		return
	}

	previousStock := product.Quantity
	newStock := previousStock - saleRequest.Quantity

	total := float64(saleRequest.Quantity) * product.SellingPrice

	// Create the sale transaction.
	var saleID int

	err = tx.QueryRow(
		r.Context(),
		`INSERT INTO sale_transactions (
			total,
			amount_paid,
			remaining_amount,
			payment_method,
			payment_status,
			date
		)
		VALUES ($1, $1, 0, 'cash', 'paid', $2)
		RETURNING id`,
		total,
		time.Now(),
	).Scan(&saleID)

	if err != nil {
		http.Error(
			w,
			"Failed to save sale",
			http.StatusInternalServerError,
		)
		return
	}

	// Create the sale item.
	_, err = tx.Exec(
		r.Context(),
		`INSERT INTO sale_items (
        sale_id,
        product_id,
        product_name,
        quantity,
        unit_price,
        unit_cost,
        total
    )
    VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		saleID,
		product.ID,
		product.Name,
		saleRequest.Quantity,
		product.SellingPrice,
		product.PurchasePrice,
		total,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to save sale item",
			http.StatusInternalServerError,
		)
		return
	}

	// Reduce product stock.
	_, err = tx.Exec(
		r.Context(),
		`UPDATE products
		SET quantity = $1
		WHERE id = $2`,
		newStock,
		product.ID,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to update product stock",
			http.StatusInternalServerError,
		)
		return
	}

	// Record stock movement.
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
		VALUES ($1, 'sale', $2, $3, $4, $5)`,
		product.ID,
		saleRequest.Quantity,
		previousStock,
		newStock,
		"Product sold",
	)

	if err != nil {
		http.Error(
			w,
			"Failed to record stock movement",
			http.StatusInternalServerError,
		)
		return
	}

	// Complete the whole sale transaction.
	err = tx.Commit(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to complete sale",
			http.StatusInternalServerError,
		)
		return
	}

	sale := models.Sale{
		ID:          saleID,
		ProductID:   product.ID,
		ProductName: product.Name,
		Quantity:    saleRequest.Quantity,
		UnitPrice:   product.SellingPrice,
		Total:       total,
		Date:        time.Now().Format(time.RFC3339),
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(sale)
}

// GetSales returns all simple sales from PostgreSQL.
func GetSales(w http.ResponseWriter, r *http.Request) {

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT
			st.id,
			si.product_id,
			si.product_name,
			si.quantity,
			si.unit_price,
			si.total,
			st.date
		FROM sale_transactions st
		INNER JOIN sale_items si
			ON si.sale_id = st.id
		ORDER BY st.id`,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get sales",
			http.StatusInternalServerError,
		)
		return
	}

	defer rows.Close()

	sales := make([]models.Sale, 0)

	for rows.Next() {

		var sale models.Sale
		var saleDate time.Time

		err := rows.Scan(
			&sale.ID,
			&sale.ProductID,
			&sale.ProductName,
			&sale.Quantity,
			&sale.UnitPrice,
			&sale.Total,
			&saleDate,
		)

		if err != nil {
			http.Error(
				w,
				"Failed to read sales",
				http.StatusInternalServerError,
			)
			return
		}

		sale.Date = saleDate.Format(time.RFC3339)

		sales = append(sales, sale)
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(sales)
}

// GetSale returns one sale by ID.
func GetSale(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/sales/",
	)

	saleID, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid sale ID",
			http.StatusBadRequest,
		)
		return
	}

	var sale models.Sale
	var saleDate time.Time

	err = database.DB.QueryRow(
		r.Context(),
		`SELECT
			st.id,
			si.product_id,
			si.product_name,
			si.quantity,
			si.unit_price,
			si.total,
			st.date
		FROM sale_transactions st
		INNER JOIN sale_items si
			ON si.sale_id = st.id
		WHERE st.id = $1
		LIMIT 1`,
		saleID,
	).Scan(
		&sale.ID,
		&sale.ProductID,
		&sale.ProductName,
		&sale.Quantity,
		&sale.UnitPrice,
		&sale.Total,
		&saleDate,
	)

	if err != nil {
		http.Error(
			w,
			"Sale not found",
			http.StatusNotFound,
		)
		return
	}

	sale.Date = saleDate.Format(time.RFC3339)

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(sale)
}
