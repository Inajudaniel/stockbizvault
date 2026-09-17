package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"stockbizvault/models"
)

// Temporary sales storage.
// Later, this will be replaced with PostgreSQL.
var Sales = []models.Sale{}

// CreateSale creates a sale and reduces product stock.
func CreateSale(w http.ResponseWriter, r *http.Request) {

	var saleRequest models.SaleRequest

	err := json.NewDecoder(r.Body).Decode(&saleRequest)

	if err != nil {
		http.Error(
			w,
			"Invalid sale data",
			http.StatusBadRequest,
		)
		return
	}

	if saleRequest.ProductID <= 0 {
		http.Error(
			w,
			"Product ID must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	if saleRequest.Quantity <= 0 {
		http.Error(
			w,
			"Sale quantity must be greater than zero",
			http.StatusBadRequest,
		)
		return
	}

	// Find the product.
	for i := range Products {

		if Products[i].ID == saleRequest.ProductID {

			// Check available stock.
			if saleRequest.Quantity > Products[i].Quantity {
				http.Error(
					w,
					"Insufficient stock",
					http.StatusBadRequest,
				)
				return
			}

			// Save the previous stock quantity.
			previousStock := Products[i].Quantity

			// Reduce product stock.
			Products[i].Quantity -= saleRequest.Quantity

			// Save the new stock quantity.
			newStock := Products[i].Quantity

			// Calculate total sale amount.
			total := float64(saleRequest.Quantity) *
				Products[i].SellingPrice

			// Create the sale record.
			newSale := models.Sale{
				ID:          len(Sales) + 1,
				ProductID:   Products[i].ID,
				ProductName: Products[i].Name,
				Quantity:    saleRequest.Quantity,
				UnitPrice:   Products[i].SellingPrice,
				Total:       total,
				Date:        time.Now().Format(time.RFC3339),
			}

			// Save the sale.
			Sales = append(Sales, newSale)

			// Record the stock movement.
			movement := models.StockMovement{
				ID:            len(StockMovements) + 1,
				ProductID:     Products[i].ID,
				Type:          "sale",
				Quantity:      saleRequest.Quantity,
				PreviousStock: previousStock,
				NewStock:      newStock,
				Reason:        "Product sold",
			}

			StockMovements = append(
				StockMovements,
				movement,
			)

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			w.WriteHeader(http.StatusCreated)

			json.NewEncoder(w).Encode(newSale)

			return
		}
	}

	http.Error(
		w,
		"Product not found",
		http.StatusNotFound,
	)
}

// GetSales returns all sales.
func GetSales(w http.ResponseWriter, r *http.Request) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(Sales)
}

// GetSale returns one sale by ID.
func GetSale(w http.ResponseWriter, r *http.Request) {

	idText := strings.TrimPrefix(
		r.URL.Path,
		"/api/sales/",
	)

	var saleID int

	_, err := fmt.Sscanf(idText, "%d", &saleID)

	if err != nil {
		http.Error(
			w,
			"Invalid sale ID",
			http.StatusBadRequest,
		)
		return
	}

	for _, sale := range Sales {

		if sale.ID == saleID {

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			json.NewEncoder(w).Encode(sale)
			return
		}
	}

	http.Error(
		w,
		"Sale not found",
		http.StatusNotFound,
	)
}
