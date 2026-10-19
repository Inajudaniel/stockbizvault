
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"stockbizvault/database"
	"stockbizvault/models"
)

// GetCustomers returns all customers from PostgreSQL.
func GetCustomers(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(
		r.Context(),
		`SELECT id, name, phone, email, address, balance
		 FROM customers
		 ORDER BY id`,
	)
	if err != nil {
		http.Error(w, "Failed to get customers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	customers := []models.Customer{}

	for rows.Next() {
		var customer models.Customer

		err := rows.Scan(
			&customer.ID,
			&customer.Name,
			&customer.Phone,
			&customer.Email,
			&customer.Address,
			&customer.Balance,
		)
		if err != nil {
			http.Error(w, "Failed to read customers", http.StatusInternalServerError)
			return
		}

		customers = append(customers, customer)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Failed to read customers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customers)
}

// AddCustomer creates a new customer.
func AddCustomer(w http.ResponseWriter, r *http.Request) {
	var customer models.Customer

	if err := json.NewDecoder(r.Body).Decode(&customer); err != nil {
		http.Error(w, "Invalid customer data", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(customer.Name) == "" {
		http.Error(w, "Customer name is required", http.StatusBadRequest)
		return
	}

	if customer.Balance < 0 {
		http.Error(w, "Balance cannot be negative", http.StatusBadRequest)
		return
	}

	// New customers start with zero balance.
	// Credit sales and payments manage their balance.
	err := database.DB.QueryRow(
		r.Context(),
		`INSERT INTO customers (name, phone, email, address)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, name, phone, email, address, balance`,
		customer.Name,
		customer.Phone,
		customer.Email,
		customer.Address,
	).Scan(
		&customer.ID,
		&customer.Name,
		&customer.Phone,
		&customer.Email,
		&customer.Address,
		&customer.Balance,
	)

	if err != nil {
		http.Error(w, "Failed to create customer", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(customer)
}

// GetCustomer returns one customer by ID.
func GetCustomer(w http.ResponseWriter, r *http.Request) {
	id, ok := customerIDFromPath(w, r)
	if !ok {
		return
	}

	var customer models.Customer

	err := database.DB.QueryRow(
		r.Context(),
		`SELECT id, name, phone, email, address, balance
		 FROM customers
		 WHERE id = $1`,
		id,
	).Scan(
		&customer.ID,
		&customer.Name,
		&customer.Phone,
		&customer.Email,
		&customer.Address,
		&customer.Balance,
	)

	if err != nil {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customer)
}

// UpdateCustomer updates a customer's profile without changing their balance.
func UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	id, ok := customerIDFromPath(w, r)
	if !ok {
		return
	}

	var updatedCustomer models.Customer

	if err := json.NewDecoder(r.Body).Decode(&updatedCustomer); err != nil {
		http.Error(w, "Invalid customer data", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(updatedCustomer.Name) == "" {
		http.Error(w, "Customer name is required", http.StatusBadRequest)
		return
	}

	err := database.DB.QueryRow(
		r.Context(),
		`UPDATE customers
		 SET name = $1, phone = $2, email = $3, address = $4
		 WHERE id = $5
		 RETURNING id, name, phone, email, address, balance`,
		updatedCustomer.Name,
		updatedCustomer.Phone,
		updatedCustomer.Email,
		updatedCustomer.Address,
		id,
	).Scan(
		&updatedCustomer.ID,
		&updatedCustomer.Name,
		&updatedCustomer.Phone,
		&updatedCustomer.Email,
		&updatedCustomer.Address,
		&updatedCustomer.Balance,
	)

	if err != nil {
		http.Error(w, "Customer not found or update failed", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedCustomer)
}

// DeleteCustomer deletes a customer who has no linked financial records.
func DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	id, ok := customerIDFromPath(w, r)
	if !ok {
		return
	}

	tag, err := database.DB.Exec(
		r.Context(),
		`DELETE FROM customers WHERE id = $1`,
		id,
	)

	if err != nil {
		http.Error(
			w,
			"Cannot delete customer; check for linked debts, payments, or sales",
			http.StatusConflict,
		)
		return
	}

	if tag.RowsAffected() == 0 {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Customer deleted successfully",
	})
}

// customerIDFromPath extracts the customer ID from the URL.
func customerIDFromPath(w http.ResponseWriter, r *http.Request) (int, bool) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	path = strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(path)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return 0, false
	}

	return id, true
}
