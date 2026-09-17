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

// Temporary stock movement storage.
// Later, we will replace this with PostgreSQL.
var StockMovements = []models.StockMovement{}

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

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(Products)
}

// GetNextProductID returns the next available product ID.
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
		http.Error(
			w,
			validationError,
			http.StatusBadRequest,
		)
		return
	}

	// Give the new product an ID.
	newProduct.ID = GetNextProductID()

	// Add the new product to the list.
	Products = append(Products, newProduct)

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	// 201 means "Created".
	w.WriteHeader(http.StatusCreated)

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

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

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

			json.NewEncoder(w).Encode(updatedProduct)

			return
		}
	}

	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}

// DeleteProduct deletes a product by ID.
func DeleteProduct(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	for i, product := range Products {

		if product.ID == id {

			Products = append(
				Products[:i],
				Products[i+1:]...,
			)

			w.WriteHeader(http.StatusNoContent)

			return
		}
	}

	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}

// GetProduct returns one product by ID.
func GetProduct(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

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

	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}

// SearchProducts searches for products by name, brand,
// SKU, barcode, category, or size.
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

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(results)
}

// GetLowStockProducts returns products that have reached
// or fallen below their minimum stock level.
func GetLowStockProducts(w http.ResponseWriter, r *http.Request) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	lowStockProducts := make([]models.Product, 0)

	for _, product := range Products {

		if product.Quantity <= product.MinimumStock {
			lowStockProducts = append(
				lowStockProducts,
				product,
			)
		}
	}

	json.NewEncoder(w).Encode(lowStockProducts)
}

// StockIn adds new stock to an existing product
// and records the stock movement.
func StockIn(w http.ResponseWriter, r *http.Request) {

	// Example:
	// /api/products/1/stock-in

	path := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	idText := strings.TrimSuffix(
		path,
		"/stock-in",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	var stockRequest models.StockRequest

	err = json.NewDecoder(r.Body).Decode(&stockRequest)

	if err != nil {
		http.Error(
			w,
			"Invalid stock data",
			http.StatusBadRequest,
		)
		return
	}

	if stockRequest.Quantity <= 0 {
		http.Error(
			w,
			"Stock quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	for i := range Products {

		if Products[i].ID == id {

			previousStock := Products[i].Quantity

			Products[i].Quantity += stockRequest.Quantity

			newStock := Products[i].Quantity

			movement := models.StockMovement{
				ID:            len(StockMovements) + 1,
				ProductID:     id,
				Type:          "stock-in",
				Quantity:      stockRequest.Quantity,
				PreviousStock: previousStock,
				NewStock:      newStock,
				Reason:        "New stock received",
			}

			StockMovements = append(
				StockMovements,
				movement,
			)

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			json.NewEncoder(w).Encode(Products[i])

			return
		}
	}

	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}

// GetStockMovements returns the stock movement history
// for a specific product.
func GetStockMovements(w http.ResponseWriter, r *http.Request) {

	// Example:
	// /api/products/1/stock-movements

	path := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	idText := strings.TrimSuffix(
		path,
		"/stock-movements",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	movements := make([]models.StockMovement, 0)

	for _, movement := range StockMovements {

		if movement.ProductID == id {
			movements = append(
				movements,
				movement,
			)
		}
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(movements)
}

// StockOut removes stock from an existing product
// and records the stock movement.
func StockOut(w http.ResponseWriter, r *http.Request) {

	// Example:
	// /api/products/1/stock-out

	path := strings.TrimPrefix(
		r.URL.Path,
		"/api/products/",
	)

	idText := strings.TrimSuffix(
		path,
		"/stock-out",
	)

	id, err := strconv.Atoi(idText)

	if err != nil {
		http.Error(
			w,
			"Invalid product ID",
			http.StatusBadRequest,
		)
		return
	}

	var stockRequest models.StockRequest

	err = json.NewDecoder(r.Body).Decode(&stockRequest)

	if err != nil {
		http.Error(
			w,
			"Invalid stock data",
			http.StatusBadRequest,
		)
		return
	}

	// Stock quantity must be greater than zero.
	if stockRequest.Quantity <= 0 {
		http.Error(
			w,
			"Stock quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	// Find the product.
	for i := range Products {

		if Products[i].ID == id {

			// Remember the stock before removing stock.
			previousStock := Products[i].Quantity

			// Make sure there is enough stock.
			if stockRequest.Quantity > Products[i].Quantity {
				http.Error(
					w,
					"Insufficient stock",
					http.StatusBadRequest,
				)
				return
			}

			// Remove the stock.
			Products[i].Quantity -= stockRequest.Quantity

			// Remember the new stock.
			newStock := Products[i].Quantity

			// Create the movement record.
			movement := models.StockMovement{
				ID:            len(StockMovements) + 1,
				ProductID:     id,
				Type:          "stock-out",
				Quantity:      stockRequest.Quantity,
				PreviousStock: previousStock,
				NewStock:      newStock,
				Reason:        "Stock removed",
			}

			// Save the movement.
			StockMovements = append(
				StockMovements,
				movement,
			)

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			// Return the updated product.
			json.NewEncoder(w).Encode(Products[i])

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
