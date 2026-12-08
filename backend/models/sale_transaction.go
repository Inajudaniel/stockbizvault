package models

type SaleTransaction struct {
	ID              int     `json:"id"`
	CustomerID      int     `json:"customerId"`
	Total           float64 `json:"total"`
	AmountPaid      float64 `json:"amountPaid"`
	RemainingAmount float64 `json:"remainingAmount"`
	PaymentMethod   string  `json:"paymentMethod"`
	PaymentStatus   string  `json:"paymentStatus"`
	DueDate         string  `json:"dueDate"`
	Date            string  `json:"date"`
}

type SaleItem struct {
	ID          int     `json:"id"`
	SaleID      int     `json:"saleId"`
	ProductID   int     `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	UnitCost    float64 `json:"unitCost"`
	Total       float64 `json:"total"`
}

type SaleTransactionRequest struct {
	CustomerID    int        `json:"customerId"`
	PaymentMethod string     `json:"paymentMethod"`
	AmountPaid    float64    `json:"amountPaid"`
	DueDate       string     `json:"dueDate"`
	Items         []SaleItem `json:"items"`
}
