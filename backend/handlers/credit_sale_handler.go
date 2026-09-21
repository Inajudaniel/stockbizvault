package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"stockbizvault/models"
)

var CreditSales = []models.CreditSale{}

func GetNextCreditSaleID() int {
	nextID := 1

	for _, sale := range CreditSales {
		if sale.ID >= nextID {
			nextID = sale.ID + 1
		}
	}

	return nextID
}

func CreateCreditSale(w http.ResponseWriter, r *http.Request) {
	var request models.CreditSaleRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid credit sale data", http.StatusBadRequest)
		return
	}

	// Validate customer.
	if request.CustomerID <= 0 {
		http.Error(w, "Customer ID is required", http.StatusBadRequest)
		return
	}

	// Validate product.
	if request.ProductID <= 0 {
		http.Error(w, "Product ID is required", http.StatusBadRequest)
		return
	}

	// Validate quantity.
	if request.Quantity <= 0 {
		http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
		return
	}

	// Validate due date.
	if request.DueDate == "" {
		http.Error(w, "Due date is required", http.StatusBadRequest)
		return
	}

	// Check that customer exists.
	customerExists := false

	for _, customer := range Customers {
		if customer.ID == request.CustomerID {
			customerExists = true
			break
		}
	}

	if !customerExists {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}

	// Find the product.
	for i := range Products {

		if Products[i].ID == request.ProductID {

			// Check stock.
			if request.Quantity > Products[i].Quantity {
				http.Error(w, "Insufficient stock", http.StatusBadRequest)
				return
			}

			previousStock := Products[i].Quantity

			// Use the product's selling price.
			unitPrice := Products[i].SellingPrice

			total := float64(request.Quantity) * unitPrice

			// Reduce stock.
			Products[i].Quantity -= request.Quantity

			newStock := Products[i].Quantity

			// Create credit sale.
			creditSale := models.CreditSale{
				ID:          GetNextCreditSaleID(),
				CustomerID:  request.CustomerID,
				ProductID:   Products[i].ID,
				ProductName: Products[i].Name,
				Quantity:    request.Quantity,
				UnitPrice:   unitPrice,
				Total:       total,
				DueDate:     request.DueDate,
				Date:        time.Now().Format(time.RFC3339),
			}

			CreditSales = append(CreditSales, creditSale)

			// Record stock movement.
			movement := models.StockMovement{
				ID:            len(StockMovements) + 1,
				ProductID:     Products[i].ID,
				Type:          "credit-sale",
				Quantity:      request.Quantity,
				PreviousStock: previousStock,
				NewStock:      newStock,
				Reason:        "Product sold on credit",
			}

			StockMovements = append(StockMovements, movement)

			// Create the customer's debt.
			debt := models.Debt{
				ID:              GetNextDebtID(),
				CustomerID:      request.CustomerID,
				Description:     creditSale.ProductName,
				TotalAmount:     total,
				AmountPaid:      0,
				RemainingAmount: total,
				DueDate:         request.DueDate,
				Status:          "unpaid",
				CreatedAt:       time.Now().Format(time.RFC3339),
			}

			Debts = append(Debts, debt)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)

			json.NewEncoder(w).Encode(map[string]interface{}{
				"creditSale": creditSale,
				"debt":       debt,
			})

			return
		}
	}

	http.Error(w, "Product not found", http.StatusNotFound)
}
