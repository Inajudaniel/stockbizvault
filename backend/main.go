package main

import (
	"fmt"
	"net/http"
	"strings"

	"stockbizvault/handlers"
)

// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to StockBizVault!")
}

func main() {

	// =========================
	// HOME ROUTE
	// =========================
	// GET /
	http.HandleFunc("/", homeHandler)
	// =========================
	// SALES ROUTE
	// =========================
	// POST /api/sales

	// =========================
	// SALES ROUTES
	// =========================
	// GET  /api/sales
	// POST /api/sales

	http.HandleFunc("/api/sales", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetSales(w, r)
			return
		}

		if r.Method == http.MethodPost {
			handlers.CreateSale(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})

	// =========================
	// DASHBOARD ROUTE
	// =========================
	// GET /api/dashboard

	http.HandleFunc("/api/dashboard", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		handlers.GetDashboard(w, r)
	})

	// =========================
	// PRODUCT ROUTES
	// =========================
	// GET  /api/products -> Get all products
	// POST /api/products -> Add a new product
	http.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetProducts(w, r)
			return
		}

		if r.Method == http.MethodPost {
			handlers.AddProduct(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})

	// =========================
	// PRODUCT SEARCH
	// =========================
	// GET /api/products/search?q=milk
	http.HandleFunc("/api/products/search", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		handlers.SearchProducts(w, r)
	})

	// =========================
	// LOW-STOCK PRODUCTS
	// =========================
	// GET /api/products/low-stock
	http.HandleFunc("/api/products/low-stock", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		handlers.GetLowStockProducts(w, r)
	})

	// =========================
	// SINGLE PRODUCT + STOCK IN
	// =========================
	// GET    /api/products/1
	// PUT    /api/products/1
	// DELETE /api/products/1
	// POST   /api/products/2/stock-in

	http.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {

		// Check if this is a stock movement history request.
		if strings.HasSuffix(r.URL.Path, "/stock-movements") {

			if r.Method != http.MethodGet {
				http.Error(
					w,
					"Method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			handlers.GetStockMovements(w, r)
			return
		}

		// Check if this is a stock-in request.
		if strings.HasSuffix(r.URL.Path, "/stock-in") {

			if r.Method != http.MethodPost {
				http.Error(
					w,
					"Method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			handlers.StockIn(w, r)
			return
		}

		// Check if this is a stock-out request.
		if strings.HasSuffix(r.URL.Path, "/stock-out") {

			if r.Method != http.MethodPost {
				http.Error(
					w,
					"Method not allowed",
					http.StatusMethodNotAllowed,
				)
				return
			}

			handlers.StockOut(w, r)
			return
		}
		// Get one product.
		if r.Method == http.MethodGet {
			handlers.GetProduct(w, r)
			return
		}

		// Update one product.
		if r.Method == http.MethodPut {
			handlers.UpdateProduct(w, r)
			return
		}

		// Delete one product.
		if r.Method == http.MethodDelete {
			handlers.DeleteProduct(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})

	// =========================
	// START SERVER
	// =========================

	fmt.Println("StockBizVault backend running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Server error:", err)
	}
}
