package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"stockbizvault/models"
)

var SaleTransactions = []models.SaleTransaction{}
var SaleItems = []models.SaleItem{}

func GetNextSaleTransactionID() int {
	nextID := 1

	for _, sale := range SaleTransactions {
		if sale.ID >= nextID {
			nextID = sale.ID + 1
		}
	}

	return nextID
}

func GetNextSaleItemID() int {
	nextID := 1

	for _, item := range SaleItems {
		if item.ID >= nextID {
			nextID = item.ID + 1
		}
	}

	return nextID
}

func CreateSaleTransaction(w http.ResponseWriter, r *http.Request) {
	var request models.SaleTransactionRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid sale transaction data", http.StatusBadRequest)
		return
	}

	if len(request.Items) == 0 {
		http.Error(w, "At least one product is required", http.StatusBadRequest)
		return
	}

	if request.PaymentMethod == "" {
		http.Error(w, "Payment method is required", http.StatusBadRequest)
		return
	}

	// Create a unique ID for this sale.
	saleID := GetNextSaleTransactionID()

	total := 0.0

	transactionItems := []models.SaleItem{}

	// Check every item before changing stock.
	for _, requestedItem := range request.Items {

		if requestedItem.ProductID <= 0 {
			http.Error(w, "Product ID is required", http.StatusBadRequest)
			return
		}

		if requestedItem.Quantity <= 0 {
			http.Error(
				w,
				"Quantity must be greater than zero",
				http.StatusBadRequest,
			)
			return
		}

		productFound := false

		for _, product := range Products {

			if product.ID == requestedItem.ProductID {

				productFound = true

				if requestedItem.Quantity > product.Quantity {
					http.Error(
						w,
						"Insufficient stock for product: "+product.Name,
						http.StatusBadRequest,
					)
					return
				}

				unitPrice := product.SellingPrice
				itemTotal := float64(requestedItem.Quantity) * unitPrice

				item := models.SaleItem{
					ID: GetNextSaleItemID() + len(transactionItems),
					SaleID:      saleID,
					ProductID:   product.ID,
					ProductName: product.Name,
					Quantity:    requestedItem.Quantity,
					UnitPrice:   unitPrice,
					Total:       itemTotal,
				}

				transactionItems = append(transactionItems, item)

				total += itemTotal

				break
			}
		}

		if !productFound {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
	}

	// Now that every item has passed validation,
	// reduce the stock.
	for _, item := range transactionItems {

		for i := range Products {

			if Products[i].ID == item.ProductID {

				previousStock := Products[i].Quantity

				Products[i].Quantity -= item.Quantity

				newStock := Products[i].Quantity

				movement := models.StockMovement{
					ID:            len(StockMovements) + 1,
					ProductID:     Products[i].ID,
					Type:          "sale",
					Quantity:      item.Quantity,
					PreviousStock: previousStock,
					NewStock:      newStock,
					Reason:        "Product sold",
				}

				StockMovements = append(StockMovements, movement)

				break
			}
		}
	}

	// Save the sale transaction.
	sale := models.SaleTransaction{
		ID:            saleID,
		CustomerID:    request.CustomerID,
		Total:         total,
		PaymentMethod: request.PaymentMethod,
		PaymentStatus: "paid",
		Date:          time.Now().Format(time.RFC3339),
	}

	SaleTransactions = append(SaleTransactions, sale)

	// Save the sale items.
	for _, item := range transactionItems {
		SaleItems = append(SaleItems, item)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"sale":  sale,
		"items": transactionItems,
	})
}
