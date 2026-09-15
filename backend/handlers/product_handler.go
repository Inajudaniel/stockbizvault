package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"stockbizvault/models"
)

// Temporary product storage.
// Later, we will replace this with PostgreSQL.
var Products = []models.Product{
	{
		ID:         1,
		Name:       "Peak Milk",
		Category:   "Milk",
		Brand:      "Peak",
		Price:      1200,
		Quantity:   50,
		ExpiryDate: "2027-08-20",
	},
}

// GetProducts returns all products.
func GetProducts(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(Products)
}

// AddProduct adds a new product.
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

	// Give the new product an ID.
	newProduct.ID = len(Products) + 1

	// Add the new product to the list.
	Products = append(Products, newProduct)

	// Tell the browser we are returning JSON.
	w.Header().Set("Content-Type", "application/json")

	// 201 means "Created".
	w.WriteHeader(http.StatusCreated)

	// Return the newly created product.
	json.NewEncoder(w).Encode(newProduct)
}

// UpdateProduct updates an existing product.
func UpdateProduct(w http.ResponseWriter, r *http.Request) {

	// Example:
	// /api/products/1
	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	// Convert the ID from string to integer.
	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	// Store the updated product.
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

	// Find the product.
	for i, product := range Products {

		if product.ID == id {

			// Keep the original ID.
			updatedProduct.ID = id

			// Replace the old product.
			Products[i] = updatedProduct

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			// Return the updated product.
			json.NewEncoder(w).Encode(updatedProduct)

			return
		}
	}

	// Product was not found.
	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}
// DeleteProduct deletes a product by ID.
func DeleteProduct(w http.ResponseWriter, r *http.Request) {

	// Get the ID from the URL.
	// Example:
	// /api/products/2
	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	// Convert the ID to an integer.
	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	// Search for the product.
	for i, product := range Products {

		if product.ID == id {

			// Remove the product from the slice.
			Products = append(
				Products[:i],
				Products[i+1:]...,
			)

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			w.WriteHeader(http.StatusNoContent)

			return
		}
	}

	// Product was not found.
	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}
// GetProduct returns one product by ID.
func GetProduct(w http.ResponseWriter, r *http.Request) {

	// Get the ID from the URL.
	// Example:
	// /api/products/2
	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	// Convert the ID from string to integer.
	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	// Search for the product.
	for _, product := range Products {

		if product.ID == id {

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			json.NewEncoder(w).Encode(product)

			return
		}
	}

	// Product was not found.
	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}