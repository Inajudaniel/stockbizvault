package models

// Payment represents a payment made toward a customer's debt.
type Payment struct {
	ID          int     `json:"id"`
	CustomerID  int     `json:"customerId"`
	DebtID      int     `json:"debtId"`
	Amount      float64 `json:"amount"`
	Method      string  `json:"method"`
	Note        string  `json:"note"`
	PaymentDate string  `json:"paymentDate"`
}
