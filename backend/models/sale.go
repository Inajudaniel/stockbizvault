package models

// Sale represents a completed sale.
type Sale struct {
	ID          int     `json:"id"`
	ProductID   int     `json:"productId"`
	ProductName string  `json:"productName"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Total       float64 `json:"total"`
	Date        string  `json:"date"`
}

// SaleRequest represents data sent when creating a sale.
type SaleRequest struct {
	ProductID int `json:"productId"`
	Quantity  int `json:"quantity"`
}
