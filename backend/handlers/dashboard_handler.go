package handlers

import (
	"encoding/json"
	"net/http"
)

// Dashboard represents summary information about the business.
type Dashboard struct {
	TotalProducts    int     `json:"totalProducts"`
	TotalStock       int     `json:"totalStock"`
	LowStockProducts int     `json:"lowStockProducts"`
	TotalSales       int     `json:"totalSales"`
	TotalRevenue     float64 `json:"totalRevenue"`
	TotalCostOfGoods float64 `json:"totalCostOfGoods"`
	GrossProfit      float64 `json:"grossProfit"`
}

// GetDashboard returns business summary information.
func GetDashboard(w http.ResponseWriter, r *http.Request) {

	totalStock := 0
	lowStockProducts := 0

	for _, product := range Products {

		totalStock += product.Quantity

		if product.Quantity <= product.MinimumStock {
			lowStockProducts++
		}
	}

	totalSales := len(Sales)

	totalRevenue := 0.0
	totalCostOfGoods := 0.0

	for _, sale := range Sales {

		totalRevenue += sale.Total

		for _, product := range Products {

			if product.ID == sale.ProductID {

				totalCostOfGoods +=
					float64(sale.Quantity) *
						product.PurchasePrice

				break
			}
		}
	}

	grossProfit := totalRevenue - totalCostOfGoods

	dashboard := Dashboard{
		TotalProducts:    len(Products),
		TotalStock:       totalStock,
		LowStockProducts: lowStockProducts,
		TotalSales:       totalSales,
		TotalRevenue:     totalRevenue,
		TotalCostOfGoods: totalCostOfGoods,
		GrossProfit:      grossProfit,
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(dashboard)
}
