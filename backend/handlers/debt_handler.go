package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"stockbizvault/models"
)

// Debts stores customer debts temporarily in memory.
var Debts = []models.Debt{}

// GetNextDebtID generates the next debt ID.
func GetNextDebtID() int {
	nextID := 1

	for _, debt := range Debts {
		if debt.ID >= nextID {
			nextID = debt.ID + 1
		}
	}

	return nextID
}

// CreateDebt creates a new customer debt.
func CreateDebt(w http.ResponseWriter, r *http.Request) {
	var debt models.Debt

	err := json.NewDecoder(r.Body).Decode(&debt)

	if err != nil {
		http.Error(
			w,
			"Invalid debt data",
			http.StatusBadRequest,
		)
		return
	}

	if debt.CustomerID <= 0 {
		http.Error(
			w,
			"Customer ID is required",
			http.StatusBadRequest,
		)
		return
	}

	if debt.TotalAmount <= 0 {
		http.Error(
			w,
			"Total amount must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	// Make sure the customer exists.
	customerExists := false

	for _, customer := range Customers {
		if customer.ID == debt.CustomerID {
			customerExists = true
			break
		}
	}

	if !customerExists {
		http.Error(
			w,
			"Customer not found",
			http.StatusNotFound,
		)
		return
	}

	// A new debt starts with no payment.
	debt.ID = GetNextDebtID()
	debt.AmountPaid = 0
	debt.RemainingAmount = debt.TotalAmount
	debt.Status = "unpaid"
	debt.CreatedAt = time.Now().Format(time.RFC3339)

	Debts = append(Debts, debt)

	// Add the outstanding debt to the customer's balance.
	for i := range Customers {
		if Customers[i].ID == debt.CustomerID {
			Customers[i].Balance += debt.RemainingAmount
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(debt)
}

// GetDebts returns all debts.
func GetDebts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(Debts)
}

// GetCustomerDebts returns all debts belonging to one customer.
func GetCustomerDebts(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	path = strings.TrimSuffix(path, "/debts")

	customerID, err := strconv.Atoi(path)

	if err != nil {
		http.Error(
			w,
			"Invalid customer ID",
			http.StatusBadRequest,
		)
		return
	}

	customerDebts := []models.Debt{}

	for _, debt := range Debts {
		if debt.CustomerID == customerID {
			customerDebts = append(customerDebts, debt)
		}
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(customerDebts)
}

// GetCustomerDebtSummary returns a summary of one customer's debts.
func GetCustomerDebtSummary(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	path = strings.TrimSuffix(path, "/debt-summary")

	customerID, err := strconv.Atoi(path)

	if err != nil {
		http.Error(
			w,
			"Invalid customer ID",
			http.StatusBadRequest,
		)
		return
	}

	// Make sure the customer exists.
	customerExists := false

	for _, customer := range Customers {
		if customer.ID == customerID {
			customerExists = true
			break
		}
	}

	if !customerExists {
		http.Error(
			w,
			"Customer not found",
			http.StatusNotFound,
		)
		return
	}

	var totalDebt float64
	var totalPaid float64
	var outstandingBalance float64
	var activeDebts int
	var paidDebts int

	for _, debt := range Debts {
		if debt.CustomerID != customerID {
			continue
		}

		totalDebt += debt.TotalAmount
		totalPaid += debt.AmountPaid
		outstandingBalance += debt.RemainingAmount

		if debt.Status == "paid" {
			paidDebts++
		} else {
			activeDebts++
		}
	}

	summary := map[string]interface{}{
		"customerId":         customerID,
		"totalDebt":          totalDebt,
		"totalPaid":          totalPaid,
		"outstandingBalance": outstandingBalance,
		"activeDebts":        activeDebts,
		"paidDebts":          paidDebts,
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(summary)
}
