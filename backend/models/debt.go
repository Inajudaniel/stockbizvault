package models

// Debt represents money a customer owes from a credit transaction.
type Debt struct {
	ID              int     `json:"id"`
	CustomerID      int     `json:"customerId"`
	Description     string  `json:"description"`
	TotalAmount     float64 `json:"totalAmount"`
	AmountPaid      float64 `json:"amountPaid"`
	RemainingAmount float64 `json:"remainingAmount"`
	DueDate         string  `json:"dueDate"`
	Status          string  `json:"status"`
	CreatedAt       string  `json:"createdAt"`
}
