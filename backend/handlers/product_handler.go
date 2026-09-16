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
		ID:            1,
		Name:          "Peak Milk",
		Brand:         "Peak",
		Category:      "Milk",
		SKU:           "PEAK-001",
		Barcode:       "1234567890123",
		Unit:          "piece",
		Size:          "500ml",
		PurchasePrice: 1000,
		SellingPrice:  1200,
		Quantity:      50,
		MinimumStock:  10,
		ExpiryDate:    "2027-08-20",
		Supplier:      "Peak Distributor",
	},
}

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

// GetProducts returns all products.
func GetProducts(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(Products)
}

// GetNextProductID returns the next available product ID.
func GetNextProductID() int {
	nextID := 1

	for _, product := range Products {
		if product.ID >= nextID {
			nextID = product.ID + 1
		}
	}

	return nextID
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

	validationError := ValidateProduct(newProduct)

	if validationError != "" {
		http.Error(w, validationError, http.StatusBadRequest)
		return

	}

	// Give the new product an ID.
	newProduct.ID = GetNextProductID()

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

	validationError := ValidateProduct(updatedProduct)

	if validationError != "" {
		http.Error(
			w,
			validationError,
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

// SearchProducts searches for products by name, brand, SKU, barcode, or category.
func SearchProducts(w http.ResponseWriter, r *http.Request) {

	query := strings.ToLower(
		strings.TrimSpace(
			r.URL.Query().Get("q"),
		),
	)

	if query == "" {
		http.Error(
			w,
			"Search query is required",
			http.StatusBadRequest,
		)
		return
	}

	results := make([]models.Product, 0)
	for _, product := range Products {

		if strings.Contains(strings.ToLower(product.Name), query) ||
			strings.Contains(strings.ToLower(product.Brand), query) ||
			strings.Contains(strings.ToLower(product.SKU), query) ||
			strings.Contains(strings.ToLower(product.Barcode), query) ||
			strings.Contains(strings.ToLower(product.Category), query) ||
			strings.Contains(strings.ToLower(product.Size), query) {
			results = append(results, product)
		}
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(results)
}
