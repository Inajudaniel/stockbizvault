package models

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