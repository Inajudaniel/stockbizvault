package models

type SaleTransaction struct {
	ID            int     `json:"id"`
	CustomerID    int     `json:"customerId"`
	Total         float64 `json:"total"`
	PaymentMethod string  `json:"paymentMethod"`
	PaymentStatus string  `json:"paymentStatus"`
	Date          string  `json:"date"`
}

type SaleItem struct {
	ID          int     `json:"id"`
	SaleID      int     `json:"saleId"`
	ProductID   int     `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Total       float64 `json:"total"`
}

type SaleTransactionRequest struct {
	CustomerID    int        `json:"customerId"`
	PaymentMethod string     `json:"paymentMethod"`
	Items         []SaleItem `json:"items"`
}
