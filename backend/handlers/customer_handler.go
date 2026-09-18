package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"stockbizvault/models"
)

// Customers stores customers temporarily in memory.
var Customers = []models.Customer{}

// GetCustomers returns all customers.
func GetCustomers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(Customers)
}

// GetNextCustomerID generates the next customer ID.
func GetNextCustomerID() int {
	nextID := 1

	for _, customer := range Customers {
		if customer.ID >= nextID {
			nextID = customer.ID + 1
		}
	}

	return nextID
}

// AddCustomer creates a new customer.
func AddCustomer(w http.ResponseWriter, r *http.Request) {
	var customer models.Customer

	err := json.NewDecoder(r.Body).Decode(&customer)

	if err != nil {
		http.Error(
			w,
			"Invalid customer data",
			http.StatusBadRequest,
		)
		return
	}

	if strings.TrimSpace(customer.Name) == "" {
		http.Error(
			w,
			"Customer name is required",
			http.StatusBadRequest,
		)
		return
	}

	if customer.Balance < 0 {
		http.Error(
			w,
			"Balance cannot be negative",
			http.StatusBadRequest,
		)
		return
	}

	customer.ID = GetNextCustomerID()

	Customers = append(Customers, customer)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(customer)
}

// GetCustomer returns one customer by ID.
func GetCustomer(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	idText := strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid customer ID",
			http.StatusBadRequest,
		)
		return
	}

	for _, customer := range Customers {
		if customer.ID == id {
			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(customer)
			return
		}
	}

	http.Error(
		w,
		"Customer not found",
		http.StatusNotFound,
	)
}

// UpdateCustomer updates an existing customer.
func UpdateCustomer(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	idText := strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid customer ID",
			http.StatusBadRequest,
		)
		return
	}

	var updatedCustomer models.Customer

	err = json.NewDecoder(r.Body).Decode(&updatedCustomer)

	if err != nil {
		http.Error(
			w,
			"Invalid customer data",
			http.StatusBadRequest,
		)
		return
	}

	if strings.TrimSpace(updatedCustomer.Name) == "" {
		http.Error(
			w,
			"Customer name is required",
			http.StatusBadRequest,
		)
		return
	}

	if updatedCustomer.Balance < 0 {
		http.Error(
			w,
			"Balance cannot be negative",
			http.StatusBadRequest,
		)
		return
	}

	for i := range Customers {
		if Customers[i].ID == id {
			updatedCustomer.ID = id

			Customers[i] = updatedCustomer

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(Customers[i])
			return
		}
	}

	http.Error(
		w,
		"Customer not found",
		http.StatusNotFound,
	)
}

// DeleteCustomer deletes a customer.
func DeleteCustomer(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	idText := strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid customer ID",
			http.StatusBadRequest,
		)
		return
	}

	for i := range Customers {
		if Customers[i].ID == id {
			Customers = append(Customers[:i], Customers[i+1:]...)

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(
				map[string]string{
					"message": "Customer deleted successfully",
				},
			)

			return
		}
	}

	http.Error(
		w,
		"Customer not found",
		http.StatusNotFound,
	)
}
