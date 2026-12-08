package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"stockbizvault/database"
	"stockbizvault/models"
)

func CreateCreditSale(w http.ResponseWriter, r *http.Request) {

	var request models.CreditSaleRequest

	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		http.Error(
			w,
			"Invalid credit sale data",
			http.StatusBadRequest,
		)
		return
	}

	// =========================
	// BASIC VALIDATION
	// =========================

	if request.CustomerID <= 0 {
		http.Error(
			w,
			"Customer ID is required",
			http.StatusBadRequest,
		)
		return
	}

	if request.ProductID <= 0 {
		http.Error(
			w,
			"Product ID is required",
			http.StatusBadRequest,
		)
		return
	}

	if request.Quantity <= 0 {
		http.Error(
			w,
			"Quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	if request.DueDate == "" {
		http.Error(
			w,
			"Due date is required",
			http.StatusBadRequest,
		)
		return
	}

	// Make sure the due date is valid.
	_, err = time.Parse("2006-01-02", request.DueDate)

	if err != nil {
		http.Error(
			w,
			"Invalid due date. Use YYYY-MM-DD",
			http.StatusBadRequest,
		)
		return
	}

	// =========================
	// START DATABASE TRANSACTION
	// =========================

	tx, err := database.DB.Begin(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to start credit sale transaction",
			http.StatusInternalServerError,
		)
		return
	}

	defer tx.Rollback(r.Context())

	// =========================
	// CHECK CUSTOMER
	// =========================

	var customerID int

	err = tx.QueryRow(
		r.Context(),
		`SELECT id
		FROM customers
		WHERE id = $1
		FOR UPDATE`,
		request.CustomerID,
	).Scan(&customerID)

	if err != nil {
		http.Error(
			w,
			"Customer not found",
			http.StatusNotFound,
		)
		return
	}

	// =========================
	// GET PRODUCT
	// =========================

	var product models.Product

	err = tx.QueryRow(
		r.Context(),
		`SELECT
			id,
			name,
			selling_price,
			quantity
		FROM products
		WHERE id = $1
		FOR UPDATE`,
		request.ProductID,
	).Scan(
		&product.ID,
		&product.Name,
		&product.SellingPrice,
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

	// =========================
	// CHECK STOCK
	// =========================

	if request.Quantity > product.Quantity {
		http.Error(
			w,
			"Insufficient stock",
			http.StatusBadRequest,
		)
		return
	}

	previousStock := product.Quantity
	newStock := previousStock - request.Quantity

	unitPrice := product.SellingPrice

	total := float64(request.Quantity) * unitPrice

	// =========================
	// CREATE SALE TRANSACTION
	// =========================

	var saleID int
	var saleDate time.Time

	err = tx.QueryRow(
		r.Context(),
		`INSERT INTO sale_transactions (
			customer_id,
			total,
			amount_paid,
			remaining_amount,
			payment_method,
			payment_status,
			due_date
		)
		VALUES (
			$1,
			$2,
			0,
			$2,
			'credit',
			'unpaid',
			$3
		)
		RETURNING id, date`,
		request.CustomerID,
		total,
		request.DueDate,
	).Scan(
		&saleID,
		&saleDate,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to create credit sale",
			http.StatusInternalServerError,
		)
		return
	}

	// =========================
	// CREATE SALE ITEM
	// =========================

	var saleItemID int

	err = tx.QueryRow(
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
    VALUES ($1, $2, $3, $4, $5, $6, $7)
    RETURNING id`,
		saleID,
		product.ID,
		product.Name,
		request.Quantity,
		unitPrice,
		product.PurchasePrice,
		total,
	).Scan(&saleItemID)

	if err != nil {
		http.Error(
			w,
			"Failed to create sale item",
			http.StatusInternalServerError,
		)
		return
	}

	// =========================
	// CREATE CUSTOMER DEBT
	// =========================

	var debtID int
	var debtCreatedAt time.Time

	err = tx.QueryRow(
		r.Context(),
		`INSERT INTO debts (
			customer_id,
			sale_id,
			description,
			total_amount,
			amount_paid,
			remaining_amount,
			due_date,
			status
		)
		VALUES (
			$1,
			$2,
			$3,
			$4,
			0,
			$4,
			$5,
			'unpaid'
		)
		RETURNING id, created_at`,
		request.CustomerID,
		saleID,
		product.Name,
		total,
		request.DueDate,
	).Scan(
		&debtID,
		&debtCreatedAt,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to create customer debt",
			http.StatusInternalServerError,
		)
		return
	}

	// =========================
	// UPDATE CUSTOMER BALANCE
	// =========================

	_, err = tx.Exec(
		r.Context(),
		`UPDATE customers
		SET balance = balance + $1
		WHERE id = $2`,
		total,
		request.CustomerID,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to update customer balance",
			http.StatusInternalServerError,
		)
		return
	}

	// =========================
	// UPDATE PRODUCT STOCK
	// =========================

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

	// =========================
	// RECORD STOCK MOVEMENT
	// =========================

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
                VALUES (
                        $1,
                        'credit-sale',
                        $2,
                        $3,
                        $4,
                        'Product sold on credit'
                )`,
		product.ID,
		request.Quantity,
		previousStock,
		newStock,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to record stock movement",
			http.StatusInternalServerError,
		)
		return
	}

	// =========================
	// COMMIT TRANSACTION
	// =========================

	err = tx.Commit(r.Context())

	if err != nil {
		http.Error(
			w,
			"Failed to complete credit sale",
			http.StatusInternalServerError,
		)
		return
	}

	// =========================
	// CREATE RESPONSE OBJECTS
	// =========================

	creditSale := models.CreditSale{
		ID:          saleID,
		CustomerID:  request.CustomerID,
		ProductID:   product.ID,
		ProductName: product.Name,
		Quantity:    request.Quantity,
		UnitPrice:   unitPrice,
		Total:       total,
		DueDate:     request.DueDate,
		Date:        saleDate.Format(time.RFC3339),
	}

	debt := models.Debt{
		ID:              debtID,
		CustomerID:      request.CustomerID,
		SaleID:          saleID,
		Description:     product.Name,
		TotalAmount:     total,
		AmountPaid:      0,
		RemainingAmount: total,
		DueDate:         request.DueDate,
		Status:          "unpaid",
		CreatedAt:       debtCreatedAt.Format(time.RFC3339),
	}

	// =========================
	// SEND RESPONSE
	// =========================

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"creditSale": creditSale,
			"debt":       debt,
			"saleItemId": saleItemID,
		},
	)
}
