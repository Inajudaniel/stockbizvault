package main

import (
	"fmt"
	"net/http"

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
	// SINGLE PRODUCT ROUTES
	// =========================
	// GET    /api/products/1 -> Get product 1
	// PUT    /api/products/1 -> Update product 1
	// DELETE /api/products/1 -> Delete product 1
	http.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetProduct(w, r)
			return
		}

		if r.Method == http.MethodPut {
			handlers.UpdateProduct(w, r)
			return
		}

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
