package models

type Product struct {
	ID          int
	Name        string
	Category    string
	Brand       string
	Price       float64
	Quantity    int
	ExpiryDate  string
}