package models

import "time"

// Product represents a product in StockBizVault.
type Product struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	Brand         string  `json:"brand"`
	Category      string  `json:"category"`
	SKU           string  `json:"sku"`
	Barcode       string  `json:"barcode"`
	Unit          string  `json:"unit"`
	Size          string  `json:"size"`
	PurchasePrice float64 `json:"purchasePrice"`
	SellingPrice  float64 `json:"sellingPrice"`
	Quantity      int     `json:"quantity"`
	MinimumStock  int     `json:"minimumStock"`
	ExpiryDate    string  `json:"expiryDate"`
	Supplier      string  `json:"supplier"`
}

// StockRequest represents a request to add stock to a product.
type StockRequest struct {
    Quantity int    `json:"quantity"`
    Reason   string `json:"reason"`
}


// StockMovement represents a change in product stock.
type StockMovement struct {
	ID            int    `json:"id"`
	ProductID     int    `json:"productId"`
	Type          string `json:"type"`
	Quantity 	  int    `json:"quantity"`
	PreviousStock int    `json:"previousStock"`
	NewStock      int    `json:"newStock"`
	Reason        string `json:"reason"`
	CreatedAt     time.Time `json:"createdAt"`
}
