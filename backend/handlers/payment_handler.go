package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"stockbizvault/database"
	"stockbizvault/models"

	"github.com/jackc/pgx/v5"
)

// CreatePayment records a payment toward a customer's debt.
func CreatePayment(w http.ResponseWriter, r *http.Request) {
	var payment models.Payment

	if err := json.NewDecoder(r.Body).Decode(&payment); err != nil {
		http.Error(w, "Invalid payment data", http.StatusBadRequest)
		return
	}

	if payment.CustomerID <= 0 {
		http.Error(w, "Customer ID is required", http.StatusBadRequest)
		return
	}

	if payment.DebtID <= 0 {
		http.Error(w, "Debt ID is required", http.StatusBadRequest)
		return
	}

	if payment.Amount <= 0 {
		http.Error(w, "Payment amount must be greater than zero", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	tx, err := database.DB.Begin(ctx)
	if err != nil {
		http.Error(w, "Failed to start payment transaction", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(ctx)

	// Lock the debt so concurrent payments cannot overpay it.
	var debt models.Debt

	err = tx.QueryRow(
		ctx,
		`SELECT id, customer_id, COALESCE(sale_id, 0),
			total_amount, amount_paid, remaining_amount
		 FROM debts
		 WHERE id = $1
		 FOR UPDATE`,
		payment.DebtID,
	).Scan(
		&debt.ID,
		&debt.CustomerID,
		&debt.SaleID,
		&debt.TotalAmount,
		&debt.AmountPaid,
		&debt.RemainingAmount,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Debt not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to retrieve debt", http.StatusInternalServerError)
		}
		return
	}

	if debt.CustomerID != payment.CustomerID {
		http.Error(w, "Debt does not belong to this customer", http.StatusBadRequest)
		return
	}

	if debt.RemainingAmount <= 0 {
		http.Error(w, "Debt is already fully paid", http.StatusBadRequest)
		return
	}

	if payment.Amount > debt.RemainingAmount {
		http.Error(w, "Payment cannot be greater than remaining debt", http.StatusBadRequest)
		return
	}

	// Verify the customer exists and lock the customer's balance.
	var customerID int

	err = tx.QueryRow(
		ctx,
		`SELECT id FROM customers WHERE id = $1 FOR UPDATE`,
		payment.CustomerID,
	).Scan(&customerID)

	if err != nil {
		if err == pgx.ErrNoRows {
			http.Error(w, "Customer not found", http.StatusNotFound)
		} else {
			http.Error(w, "Failed to retrieve customer", http.StatusInternalServerError)
		}
		return
	}

	// Store the payment in PostgreSQL.
	var paymentDate time.Time

	err = tx.QueryRow(
		ctx,
		`INSERT INTO payments (
			customer_id, debt_id, amount, method, note
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, payment_date`,
		payment.CustomerID,
		payment.DebtID,
		payment.Amount,
		payment.Method,
		payment.Note,
	).Scan(&payment.ID, &paymentDate)

	if err != nil {
		http.Error(w, "Failed to save payment", http.StatusInternalServerError)
		return
	}

	newAmountPaid := debt.AmountPaid + payment.Amount
	newRemaining := debt.RemainingAmount - payment.Amount

	status := "partially-paid"
	if newRemaining <= 0.005 {
		newRemaining = 0
		status = "paid"
	}

	// Update the debt.
	_, err = tx.Exec(
		ctx,
		`UPDATE debts
		 SET amount_paid = $1,
		     remaining_amount = $2,
		     status = $3
		 WHERE id = $4`,
		newAmountPaid,
		newRemaining,
		status,
		payment.DebtID,
	)

	if err != nil {
		http.Error(w, "Failed to update debt", http.StatusInternalServerError)
		return
	}

	// Reduce the customer's outstanding balance.
	_, err = tx.Exec(
		ctx,
		`UPDATE customers
		 SET balance = GREATEST(balance - $1, 0)
		 WHERE id = $2`,
		payment.Amount,
		payment.CustomerID,
	)

	if err != nil {
		http.Error(w, "Failed to update customer balance", http.StatusInternalServerError)
		return
	}

	// Update the linked sale, if this debt belongs to a sale.
	if debt.SaleID > 0 {
		_, err = tx.Exec(
			ctx,
			`UPDATE sale_transactions
			 SET amount_paid = $1,
			     remaining_amount = $2,
			     payment_status = $3
			 WHERE id = $4`,
			newAmountPaid,
			newRemaining,
			status,
			debt.SaleID,
		)

		if err != nil {
			http.Error(w, "Failed to update sale transaction", http.StatusInternalServerError)
			return
		}
	}

	if err = tx.Commit(ctx); err != nil {
		http.Error(w, "Failed to complete payment", http.StatusInternalServerError)
		return
	}

	payment.PaymentDate = paymentDate.Format(time.RFC3339)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(payment)
}

// GetPayments returns all payments from PostgreSQL.
func GetPayments(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, customer_id, debt_id, amount, method,
			COALESCE(note, ''), payment_date
		 FROM payments
		 ORDER BY id`,
	)

	if err != nil {
		http.Error(w, "Failed to retrieve payments", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	payments := make([]models.Payment, 0)

	for rows.Next() {
		var payment models.Payment
		var paymentDate time.Time

		if err := rows.Scan(
			&payment.ID,
			&payment.CustomerID,
			&payment.DebtID,
			&payment.Amount,
			&payment.Method,
			&payment.Note,
			&paymentDate,
		); err != nil {
			http.Error(w, "Failed to read payments", http.StatusInternalServerError)
			return
		}

		payment.PaymentDate = paymentDate.Format(time.RFC3339)
		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read payments", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payments)
}

// GetCustomerPayments returns payments belonging to one customer.
func GetCustomerPayments(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	path = strings.TrimSuffix(path, "/payments")
	path = strings.TrimSuffix(path, "/")

	customerID, err := strconv.Atoi(path)
	if err != nil || customerID <= 0 {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, customer_id, debt_id, amount, method,
			COALESCE(note, ''), payment_date
		 FROM payments
		 WHERE customer_id = $1
		 ORDER BY id`,
		customerID,
	)

	if err != nil {
		http.Error(w, "Failed to retrieve customer payments", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	payments := make([]models.Payment, 0)

	for rows.Next() {
		var payment models.Payment
		var paymentDate time.Time

		if err := rows.Scan(
			&payment.ID,
			&payment.CustomerID,
			&payment.DebtID,
			&payment.Amount,
			&payment.Method,
			&payment.Note,
			&paymentDate,
		); err != nil {
			http.Error(w, "Failed to read customer payments", http.StatusInternalServerError)
			return
		}

		payment.PaymentDate = paymentDate.Format(time.RFC3339)
		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read customer payments", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payments)
}
