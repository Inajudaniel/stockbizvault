
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"stockbizvault/database"
	"stockbizvault/models"

	"github.com/jackc/pgx/v5"
)

// CreateDebt creates a new customer debt in PostgreSQL.
func CreateDebt(w http.ResponseWriter, r *http.Request) {
	var debt models.Debt

	if err := json.NewDecoder(r.Body).Decode(&debt); err != nil {
		http.Error(w, "Invalid debt data", http.StatusBadRequest)
		return
	}

	if debt.CustomerID <= 0 {
		http.Error(w, "Customer ID is required", http.StatusBadRequest)
		return
	}

	if debt.TotalAmount <= 0 {
		http.Error(w, "Total amount must be greater than zero", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(debt.DueDate) == "" {
		http.Error(w, "Due date is required", http.StatusBadRequest)
		return
	}

	tx, err := database.DB.Begin(r.Context())
	if err != nil {
		http.Error(w, "Failed to start debt transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())

	// Lock the customer row while updating their balance.
	var customerID int
	err = tx.QueryRow(
		r.Context(),
		`SELECT id FROM customers WHERE id = $1 FOR UPDATE`,
		debt.CustomerID,
	).Scan(&customerID)

	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Customer not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to find customer", http.StatusInternalServerError)
		return
	}

	// A newly created debt is unpaid.
	debt.AmountPaid = 0
	debt.RemainingAmount = debt.TotalAmount
	debt.Status = "unpaid"

	err = tx.QueryRow(
		r.Context(),
		`INSERT INTO debts
			(customer_id, sale_id, description, total_amount,
			 amount_paid, remaining_amount, due_date, status)
		 VALUES ($1, NULLIF($2, 0), NULLIF($3, ''),
		         $4, 0, $4, $5::date, 'unpaid')
		 RETURNING id, created_at`,
		debt.CustomerID,
		debt.SaleID,
		debt.Description,
		debt.TotalAmount,
		debt.DueDate,
	).Scan(&debt.ID, &debt.CreatedAt)

	if err != nil {
		http.Error(w, "Failed to create debt", http.StatusInternalServerError)
		return
	}

	// Increase the customer's outstanding balance.
	_, err = tx.Exec(
		r.Context(),
		`UPDATE customers
		 SET balance = balance + $1
		 WHERE id = $2`,
		debt.RemainingAmount,
		debt.CustomerID,
	)

	if err != nil {
		http.Error(w, "Failed to update customer balance", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		http.Error(w, "Failed to save debt", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(debt)
}

// GetDebts returns all debts.
func GetDebts(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, customer_id, COALESCE(sale_id, 0),
		        COALESCE(description, ''), total_amount,
		        amount_paid, remaining_amount,
		        TO_CHAR(due_date, 'YYYY-MM-DD'),
		        status,
		        TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SSOF')
		 FROM debts
		 ORDER BY id DESC`,
	)
	if err != nil {
		http.Error(w, "Failed to get debts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	debts := []models.Debt{}

	for rows.Next() {
		var debt models.Debt
		if err := rows.Scan(
			&debt.ID,
			&debt.CustomerID,
			&debt.SaleID,
			&debt.Description,
			&debt.TotalAmount,
			&debt.AmountPaid,
			&debt.RemainingAmount,
			&debt.DueDate,
			&debt.Status,
			&debt.CreatedAt,
		); err != nil {
			http.Error(w, "Failed to read debts", http.StatusInternalServerError)
			return
		}

		debts = append(debts, debt)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read debts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(debts)
}

// GetCustomerDebts returns debts belonging to one customer.
func GetCustomerDebts(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromDebtPath(w, r, "/debts")
	if !ok {
		return
	}

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, customer_id, COALESCE(sale_id, 0),
		        COALESCE(description, ''), total_amount,
		        amount_paid, remaining_amount,
		        TO_CHAR(due_date, 'YYYY-MM-DD'),
		        status,
		        TO_CHAR(created_at, 'YYYY-MM-DD"T"HH24:MI:SSOF')
		 FROM debts
		 WHERE customer_id = $1
		 ORDER BY id DESC`,
		customerID,
	)
	if err != nil {
		http.Error(w, "Failed to get customer debts", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	debts := []models.Debt{}

	for rows.Next() {
		var debt models.Debt
		if err := rows.Scan(
			&debt.ID,
			&debt.CustomerID,
			&debt.SaleID,
			&debt.Description,
			&debt.TotalAmount,
			&debt.AmountPaid,
			&debt.RemainingAmount,
			&debt.DueDate,
			&debt.Status,
			&debt.CreatedAt,
		); err != nil {
			http.Error(w, "Failed to read customer debts", http.StatusInternalServerError)
			return
		}

		debts = append(debts, debt)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read customer debts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(debts)
}

// GetCustomerDebtSummary returns a summary of a customer's debts.
func GetCustomerDebtSummary(w http.ResponseWriter, r *http.Request) {
	customerID, ok := customerIDFromDebtPath(w, r, "/debt-summary")
	if !ok {
		return
	}

	var summary struct {
		CustomerID         int     `json:"customerId"`
		TotalDebt          float64 `json:"totalDebt"`
		TotalPaid          float64 `json:"totalPaid"`
		OutstandingBalance float64 `json:"outstandingBalance"`
		ActiveDebts        int     `json:"activeDebts"`
		PaidDebts          int     `json:"paidDebts"`
	}

	summary.CustomerID = customerID

	err := database.DB.QueryRow(
		r.Context(),
		`SELECT
			COALESCE(SUM(total_amount), 0),
			COALESCE(SUM(amount_paid), 0),
			COALESCE(SUM(remaining_amount), 0),
			COUNT(*) FILTER (WHERE status <> 'paid'),
			COUNT(*) FILTER (WHERE status = 'paid')
		 FROM debts
		 WHERE customer_id = $1`,
		customerID,
	).Scan(
		&summary.TotalDebt,
		&summary.TotalPaid,
		&summary.OutstandingBalance,
		&summary.ActiveDebts,
		&summary.PaidDebts,
	)

	if err != nil {
		http.Error(w, "Failed to get debt summary", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}

// customerIDFromDebtPath extracts a customer ID from a debt-related URL.
func customerIDFromDebtPath(
	w http.ResponseWriter,
	r *http.Request,
	suffix string,
) (int, bool) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	path = strings.TrimSuffix(path, suffix)
	path = strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(path)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return 0, false
	}

	return id, true
}
