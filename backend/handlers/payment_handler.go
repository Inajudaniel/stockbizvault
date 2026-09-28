package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"stockbizvault/models"
)

// Payments stores customer payments temporarily in memory.
var Payments = []models.Payment{}

// GetNextPaymentID generates the next payment ID.
func GetNextPaymentID() int {
	nextID := 1

	for _, payment := range Payments {
		if payment.ID >= nextID {
			nextID = payment.ID + 1
		}
	}

	return nextID
}

// CreatePayment records a payment toward a customer's debt.
func CreatePayment(w http.ResponseWriter, r *http.Request) {
	var payment models.Payment

	err := json.NewDecoder(r.Body).Decode(&payment)
	if err != nil {
		http.Error(w, "Invalid payment data", http.StatusBadRequest)
		return
	}

	if payment.CustomerID <= 0 {
		http.Error(w, "Customer ID is required", http.StatusBadRequest)
		return
	}

	if payment.DebtID <= 0 {
		http.Error(w, "Debt ID is required", http.StatusBadRequest)
		return
	}

	if payment.Amount <= 0 {
		http.Error(w, "Payment amount must be greater than zero", http.StatusBadRequest)
		return
	}

	// Check that the customer exists.
	customerExists := false

	for _, customer := range Customers {
		if customer.ID == payment.CustomerID {
			customerExists = true
			break
		}
	}

	if !customerExists {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}

	// Find the debt.
	for i := range Debts {
		if Debts[i].ID == payment.DebtID {

			// Make sure the debt belongs to this customer.
			if Debts[i].CustomerID != payment.CustomerID {
				http.Error(
					w,
					"Debt does not belong to this customer",
					http.StatusBadRequest,
				)
				return
			}

			// Make sure the debt is not already fully paid.
			if Debts[i].RemainingAmount <= 0 {
				http.Error(
					w,
					"Debt is already fully paid",
					http.StatusBadRequest,
				)
				return
			}

			// Prevent overpayment.
			if payment.Amount > Debts[i].RemainingAmount {
				http.Error(
					w,
					"Payment cannot be greater than remaining debt",
					http.StatusBadRequest,
				)
				return
			}

			// Set payment information.
			payment.ID = GetNextPaymentID()
			payment.PaymentDate = time.Now().Format(time.RFC3339)

			// Save the payment.
			Payments = append(Payments, payment)

			// Update the debt.
			Debts[i].AmountPaid += payment.Amount
			Debts[i].RemainingAmount =
				Debts[i].TotalAmount - Debts[i].AmountPaid

			// Update debt status.
			if Debts[i].RemainingAmount == 0 {
				Debts[i].Status = "paid"
			} else {
				Debts[i].Status = "partially-paid"
			}
			for saleIndex := range SaleTransactions {
				if SaleTransactions[saleIndex].ID == Debts[i].SaleID {

					SaleTransactions[saleIndex].AmountPaid = Debts[i].AmountPaid
					SaleTransactions[saleIndex].RemainingAmount = Debts[i].RemainingAmount
					SaleTransactions[saleIndex].PaymentStatus = Debts[i].Status

					break
				}
			}

			for customerIndex := range Customers {
				if Customers[customerIndex].ID == payment.CustomerID {

					Customers[customerIndex].Balance -= payment.Amount

					if Customers[customerIndex].Balance < 0 {
						Customers[customerIndex].Balance = 0
					}

					break
				}
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)

			json.NewEncoder(w).Encode(payment)
			return
		}
	}

	http.Error(w, "Debt not found", http.StatusNotFound)
}

// GetPayments returns all payments.
func GetPayments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Payments)
}

// GetCustomerPayments returns all payments belonging to one customer.
func GetCustomerPayments(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/customers/")
	path = strings.TrimSuffix(path, "/payments")

	customerID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid customer ID", http.StatusBadRequest)
		return
	}

	customerPayments := []models.Payment{}

	for _, payment := range Payments {
		if payment.CustomerID == customerID {
			customerPayments = append(customerPayments, payment)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(customerPayments)
}
