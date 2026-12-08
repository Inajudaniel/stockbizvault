package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"stockbizvault/database"
	"stockbizvault/models"

	"github.com/jackc/pgx/v5"
)

// CreateSaleTransaction saves a sale and all related changes atomically.
func CreateSaleTransaction(w http.ResponseWriter, r *http.Request) {
	var request models.SaleTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid sale transaction data", http.StatusBadRequest)
		return
	}

	if len(request.Items) == 0 {
		http.Error(w, "At least one product is required", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(request.PaymentMethod) == "" {
		http.Error(w, "Payment method is required", http.StatusBadRequest)
		return
	}

	isCredit := request.PaymentMethod == "credit"

	if isCredit {
		if request.CustomerID <= 0 {
			http.Error(w, "Customer ID is required for credit sales", http.StatusBadRequest)
			return
		}

		if request.DueDate == "" {
			http.Error(w, "Due date is required for credit sales", http.StatusBadRequest)
			return
		}

		if _, err := time.Parse("2006-01-02", request.DueDate); err != nil {
			http.Error(w, "Invalid due date. Use YYYY-MM-DD", http.StatusBadRequest)
			return
		}
	}

	ctx := r.Context()

	tx, err := database.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Failed to start sale transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	// Check and lock the customer for credit sales.
	if isCredit {
		var customerID int

		err = tx.QueryRow(
			ctx,
			`SELECT id FROM customers WHERE id = $1 FOR UPDATE`,
			request.CustomerID,
		).Scan(&customerID)

		if err != nil {
			if err == pgx.ErrNoRows {
				http.Error(w, "Customer not found", http.StatusNotFound)
			} else {
				http.Error(w, "Failed to check customer", http.StatusInternalServerError)
			}
			return
		}
	}

	// Read and lock products.
	// Aggregate quantities to prevent repeated product IDs
	// from bypassing the stock check.
	type productInfo struct {
		ID            int
		Name          string
		SellingPrice  float64
		PurchasePrice float64
		Stock         int
		Requested     int
	}

	products := make(map[int]*productInfo)

	for _, item := range request.Items {
		if item.ProductID <= 0 {
			http.Error(w, "Product ID must be greater than zero", http.StatusBadRequest)
			return
		}

		if item.Quantity <= 0 {
			http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
			return
		}

		product, exists := products[item.ProductID]

		if !exists {
			product = &productInfo{}

			err = tx.QueryRow(
				ctx,
				`SELECT id, name, selling_price, purchase_price, quantity
				 FROM products
				 WHERE id = $1
				 FOR UPDATE`,
				item.ProductID,
			).Scan(
				&product.ID,
				&product.Name,
				&product.SellingPrice,
				&product.PurchasePrice,
				&product.Stock,
			)

			if err != nil {
				if err == pgx.ErrNoRows {
					http.Error(w, "Product not found", http.StatusNotFound)
				} else {
					http.Error(w, "Failed to retrieve product", http.StatusInternalServerError)
				}
				return
			}

			products[item.ProductID] = product
		}

		product.Requested += item.Quantity
	}

	total := 0.0

	for _, item := range request.Items {
		product := products[item.ProductID]

		if product.Requested > product.Stock {
			http.Error(
				w,
				"Insufficient stock for product: "+product.Name,
				http.StatusBadRequest,
			)
			return
		}

		total += float64(item.Quantity) * product.SellingPrice
	}

	amountPaid := request.AmountPaid

	if amountPaid < 0 {
		http.Error(w, "Amount paid cannot be negative", http.StatusBadRequest)
		return
	}

	if amountPaid > total {
		http.Error(w, "Amount paid cannot be greater than total", http.StatusBadRequest)
		return
	}

	remaining := total - amountPaid

	status := "unpaid"

	if remaining == 0 {
		status = "paid"
	} else if amountPaid > 0 {
		status = "partially-paid"
	}

	// Create the sale transaction.
	var sale models.SaleTransaction

	err = tx.QueryRow(
		ctx,
		`INSERT INTO sale_transactions (
			customer_id, total, amount_paid, remaining_amount,
			payment_method, payment_status, due_date
		)
		VALUES (
			NULLIF($1, 0), $2, $3, $4, $5, $6,
			NULLIF($7, '')::date
		)
		RETURNING id, COALESCE(customer_id, 0), total, amount_paid,
			remaining_amount, payment_method, payment_status,
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''), date`,
		request.CustomerID,
		total,
		amountPaid,
		remaining,
		request.PaymentMethod,
		status,
		request.DueDate,
	).Scan(
		&sale.ID,
		&sale.CustomerID,
		&sale.Total,
		&sale.AmountPaid,
		&sale.RemainingAmount,
		&sale.PaymentMethod,
		&sale.PaymentStatus,
		&sale.DueDate,
		&sale.Date,
	)

	if err != nil {
		http.Error(w, "Failed to save sale transaction", http.StatusInternalServerError)
		return
	}

	items := make([]models.SaleItem, 0, len(request.Items))

	// Save each item, update stock, and record stock movement.
	for _, requested := range request.Items {
		product := products[requested.ProductID]

		itemTotal := float64(requested.Quantity) * product.SellingPrice
		previousStock := product.Stock

		// Update stock in the database.
		err = tx.QueryRow(
			ctx,
			`UPDATE products
			 SET quantity = quantity - $1
			 WHERE id = $2
			 RETURNING quantity`,
			requested.Quantity,
			product.ID,
		).Scan(&product.Stock)

		if err != nil {
			http.Error(w, "Failed to update product stock", http.StatusInternalServerError)
			return
		}

		newStock := product.Stock

		// Create the sale item and save its historical purchase cost.
		var item models.SaleItem

		err = tx.QueryRow(
			ctx,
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
			sale.ID,
			product.ID,
			product.Name,
			requested.Quantity,
			product.SellingPrice,
			product.PurchasePrice,
			itemTotal,
		).Scan(&item.ID)

		if err != nil {
			http.Error(w, "Failed to save sale item", http.StatusInternalServerError)
			return
		}

		item.SaleID = sale.ID
		item.ProductID = product.ID
		item.ProductName = product.Name
		item.Quantity = requested.Quantity
		item.UnitPrice = product.SellingPrice
		item.UnitCost = product.PurchasePrice
		item.Total = itemTotal

		items = append(items, item)

		// Record stock movement.
		_, err = tx.Exec(
			ctx,
			`INSERT INTO stock_movements (
				product_id, type, quantity, previous_stock, new_stock, reason
			)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			product.ID,
			"sale",
			requested.Quantity,
			previousStock,
			newStock,
			"Product sold",
		)

		if err != nil {
			http.Error(w, "Failed to record stock movement", http.StatusInternalServerError)
			return
		}
	}

	// Create a debt only for credit sales with an outstanding balance.
	if isCredit && remaining > 0 {
		_, err = tx.Exec(
			ctx,
			`INSERT INTO debts (
				customer_id, sale_id, description, total_amount,
				amount_paid, remaining_amount, due_date, status
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			request.CustomerID,
			sale.ID,
			fmt.Sprintf("Sale #%d", sale.ID),
			total,
			amountPaid,
			remaining,
			request.DueDate,
			status,
		)

		if err != nil {
			http.Error(w, "Failed to create customer debt", http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec(
			ctx,
			`UPDATE customers SET balance = balance + $1 WHERE id = $2`,
			remaining,
			request.CustomerID,
		)

		if err != nil {
			http.Error(w, "Failed to update customer balance", http.StatusInternalServerError)
			return
		}
	}

	if err = tx.Commit(ctx); err != nil {
		http.Error(w, "Failed to complete sale transaction", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"sale":  sale,
		"items": items,
	})
}

// GetSaleTransactions retrieves sale transactions from PostgreSQL.
func GetSaleTransactions(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, COALESCE(customer_id, 0), total, amount_paid,
			remaining_amount, payment_method, payment_status,
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''), date
		 FROM sale_transactions
		 ORDER BY id`,
	)

	if err != nil {
		http.Error(w, "Failed to retrieve sale transactions", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	sales := make([]models.SaleTransaction, 0)

	for rows.Next() {
		var sale models.SaleTransaction
		var saleDate time.Time

		err = rows.Scan(
			&sale.ID,
			&sale.CustomerID,
			&sale.Total,
			&sale.AmountPaid,
			&sale.RemainingAmount,
			&sale.PaymentMethod,
			&sale.PaymentStatus,
			&sale.DueDate,
			&saleDate,
		)

		if err != nil {
			http.Error(w, "Failed to read sale transactions", http.StatusInternalServerError)
			return
		}

		sale.Date = saleDate.Format(time.RFC3339)
		sales = append(sales, sale)
	}

	if err = rows.Err(); err != nil {
		http.Error(w, "Failed to read sale transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sales)
}

// GetSaleTransaction retrieves one sale and its items by ID.
func GetSaleTransaction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/sale-transactions/")
	idText := strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(idText)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid sale transaction ID", http.StatusBadRequest)
		return
	}

	var sale models.SaleTransaction
	var saleDate time.Time

	err = database.DB.QueryRow(
		r.Context(),
		`SELECT id, COALESCE(customer_id, 0), total, amount_paid,
			remaining_amount, payment_method, payment_status,
			COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''), date
		 FROM sale_transactions
		 WHERE id = $1`,
		id,
	).Scan(
		&sale.ID,
		&sale.CustomerID,
		&sale.Total,
		&sale.AmountPaid,
		&sale.RemainingAmount,
		&sale.PaymentMethod,
		&sale.PaymentStatus,
		&sale.DueDate,
		&saleDate,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Sale transaction not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to retrieve sale transaction", http.StatusInternalServerError)
		}
		return
	}

	sale.Date = saleDate.Format(time.RFC3339)

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, sale_id, product_id, product_name, quantity,
			unit_price, COALESCE(unit_cost, 0), total
		 FROM sale_items
		 WHERE sale_id = $1
		 ORDER BY id`,
		id,
	)

	if err != nil {
		http.Error(w, "Failed to retrieve sale items", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	items := make([]models.SaleItem, 0)

	for rows.Next() {
		var item models.SaleItem

		if err := rows.Scan(
			&item.ID,
			&item.SaleID,
			&item.ProductID,
			&item.ProductName,
			&item.Quantity,
			&item.UnitPrice,
			&item.UnitCost,
			&item.Total,
		); err != nil {
			http.Error(w, "Failed to read sale items", http.StatusInternalServerError)
			return
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read sale items", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"sale":  sale,
		"items": items,
	})
}
