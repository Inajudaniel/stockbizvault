package models

type CreditSale struct {
	ID          int     `json:"id"`
	CustomerID  int     `json:"customerId"`
	ProductID   int     `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Total       float64 `json:"total"`
	DueDate     string  `json:"dueDate"`
	Date        string  `json:"date"`
}

type CreditSaleRequest struct {
	CustomerID int    `json:"customerId"`
	ProductID  int    `json:"productId"`
	Quantity   int    `json:"quantity"`
	DueDate    string `json:"dueDate"`
}
