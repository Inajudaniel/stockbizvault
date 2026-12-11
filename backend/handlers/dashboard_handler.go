package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"stockbizvault/database"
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

// GetDashboard returns business summary information from PostgreSQL.
func GetDashboard(w http.ResponseWriter, r *http.Request) {
	var dashboard Dashboard

	err := database.DB.QueryRow(
		r.Context(),
		`SELECT
			COUNT(*),
			COALESCE(SUM(quantity), 0),
			COUNT(*) FILTER (WHERE quantity <= minimum_stock)
		FROM products`,
	).Scan(
		&dashboard.TotalProducts,
		&dashboard.TotalStock,
		&dashboard.LowStockProducts,
	)

	if err != nil {
    log.Printf("Dashboard product query error: %v", err)

    http.Error(
        w,
        "Failed to get product dashboard data",
        http.StatusInternalServerError,
    )
    return
}

	err = database.DB.QueryRow(
		r.Context(),
		`SELECT
			COUNT(DISTINCT st.id),
			COALESCE(SUM(si.total), 0),
			COALESCE(
				SUM(
    				CAST(si.quantity AS NUMERIC) * COALESCE(si.unit_cost, p.purchase_price)
				),
				0
			)
		FROM sale_transactions st
		LEFT JOIN sale_items si ON si.sale_id = st.id
		LEFT JOIN products p ON p.id = si.product_id`,
	).Scan(
		&dashboard.TotalSales,
		&dashboard.TotalRevenue,
		&dashboard.TotalCostOfGoods,
	)

	if err != nil {
		http.Error(
			w,
			"Failed to get sales dashboard data",
			http.StatusInternalServerError,
		)
		return
	}

	dashboard.GrossProfit =
		dashboard.TotalRevenue - dashboard.TotalCostOfGoods

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(dashboard)
}
