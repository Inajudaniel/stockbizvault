package models

// Customer represents a customer in StockBizVault.
type Customer struct {
	ID      int     `json:"id"`
	Name    string  `json:"name"`
	Phone   string  `json:"phone"`
	Email   string  `json:"email"`
	Address string  `json:"address"`
	Balance float64 `json:"balance"`
}
