package handlers

import (
	"encoding/json"
	"net/http"

	"stockbizvault/models"
)

var Products = []models.Product{
	{
		ID:       1,
		Name:     "Peak Milk",
		Category: "Milk",
		Brand:    "Peak",
		Price:    1200,
		Quantity: 50,
		ExpiryDate: "2027-08-20",
	},
}


func GetProducts(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(Products)

}