package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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
		http.Error(
			w,
			"Invalid sale transaction data",
			http.StatusBadRequest,
		)
		return
	}

	// =========================
	// BASIC VALIDATION
	// =========================

	if len(request.Items) == 0 {
		http.Error(
			w,
			"At least one product is required",
			http.StatusBadRequest,
		)
		return
	}

	if request.PaymentMethod == "" {
		http.Error(
			w,
			"Payment method is required",
			http.StatusBadRequest,
		)
		return
	}

	// =========================
	// CREDIT SALE VALIDATION
	// =========================

	if request.PaymentMethod == "credit" && request.CustomerID <= 0 {
		http.Error(
			w,
			"Customer ID is required for credit sales",
			http.StatusBadRequest,
		)
		return
	}

	if request.PaymentMethod == "credit" {
		customerExists := false

		for _, customer := range Customers {
			if customer.ID == request.CustomerID {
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

		if request.DueDate == "" {
			http.Error(
				w,
				"Due date is required for credit sales",
				http.StatusBadRequest,
			)
			return
		}
	}

	// =========================
	// CALCULATE SALE
	// =========================

	saleID := GetNextSaleTransactionID()
	total := 0.0

	transactionItems := []models.SaleItem{}

	// =========================
	// VALIDATE ALL PRODUCTS
	// =========================

	for _, requestedItem := range request.Items {

		if requestedItem.ProductID <= 0 {
			http.Error(
				w,
				"Product ID is required",
				http.StatusBadRequest,
			)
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
					ID:          GetNextSaleItemID() + len(transactionItems),
					SaleID:      saleID,
					ProductID:   product.ID,
					ProductName: product.Name,
					Quantity:    requestedItem.Quantity,
					UnitPrice:   unitPrice,
					Total:       itemTotal,
				}

				transactionItems = append(
					transactionItems,
					item,
				)

				total += itemTotal

				break
			}
		}

		if !productFound {
			http.Error(
				w,
				"Product not found",
				http.StatusNotFound,
			)
			return
		}
	}

	// =========================
	// PAYMENT VALIDATION
	// =========================

	// IMPORTANT:
	// Payment must be validated BEFORE stock is changed.

	amountPaid := request.AmountPaid

	if amountPaid < 0 {
		http.Error(
			w,
			"Amount paid cannot be negative",
			http.StatusBadRequest,
		)
		return
	}

	if amountPaid > total {
		http.Error(
			w,
			"Amount paid cannot be greater than total",
			http.StatusBadRequest,
		)
		return
	}

	remainingAmount := total - amountPaid

	paymentStatus := "unpaid"

	if remainingAmount == 0 {
		paymentStatus = "paid"
	} else if amountPaid > 0 {
		paymentStatus = "partially-paid"
	}

	// =========================
	// REDUCE STOCK
	// =========================

	// At this point all validation has passed.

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

				StockMovements = append(
					StockMovements,
					movement,
				)

				break
			}
		}
	}

	// =========================
	// CREATE SALE TRANSACTION
	// =========================

	sale := models.SaleTransaction{
		ID:              saleID,
		CustomerID:      request.CustomerID,
		Total:           total,
		AmountPaid:      amountPaid,
		RemainingAmount: remainingAmount,
		PaymentMethod:   request.PaymentMethod,
		PaymentStatus:   paymentStatus,
		DueDate:         request.DueDate,
		Date:            time.Now().Format(time.RFC3339),
	}

	SaleTransactions = append(
		SaleTransactions,
		sale,
	)

	// =========================
	// SAVE SALE ITEMS
	// =========================

	for _, item := range transactionItems {
		SaleItems = append(
			SaleItems,
			item,
		)
	}

	// =========================
	// CREATE CUSTOMER DEBT
	// =========================

	// A debt is created only when:
	// 1. The payment method is credit
	// 2. There is still an unpaid amount

	if paymentStatus != "paid" &&
		request.PaymentMethod == "credit" {

		debt := models.Debt{
			ID:              GetNextDebtID(),
			CustomerID:      request.CustomerID,
			SaleID:          sale.ID,
			Description:     "Sale #" + fmt.Sprint(sale.ID),
			TotalAmount:     total,
			AmountPaid:      amountPaid,
			RemainingAmount: remainingAmount,
			DueDate:         request.DueDate,
			Status:          paymentStatus,
			CreatedAt:       time.Now().Format(time.RFC3339),
		}

		Debts = append(
			Debts,
			debt,
		)
	}
	for i := range Customers {
		if Customers[i].ID == request.CustomerID {
			Customers[i].Balance += remainingAmount
			break
		}
	}

	// =========================
	// SEND RESPONSE
	// =========================

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(
		map[string]interface{}{
			"sale":  sale,
			"items": transactionItems,
		},
	)
}

func GetSaleTransactions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SaleTransactions)
}

func GetSaleTransaction(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/sale-transactions/")
	idText := strings.TrimSuffix(path, "/")

	id, err := strconv.Atoi(idText)
	if err != nil {
		http.Error(
			w,
			"Invalid sale transaction ID",
			http.StatusBadRequest,
		)
		return
	}

	for _, sale := range SaleTransactions {
		if sale.ID == id {

			items := []models.SaleItem{}

			for _, item := range SaleItems {
				if item.SaleID == id {
					items = append(items, item)
				}
			}

			w.Header().Set(
				"Content-Type",
				"application/json",
			)

			json.NewEncoder(w).Encode(
				map[string]interface{}{
					"sale":  sale,
					"items": items,
				},
			)

			return
		}
	}

	http.Error(
		w,
		"Sale transaction not found",
		http.StatusNotFound,
	)
}
