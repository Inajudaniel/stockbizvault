package main

import (
	"net/http"
	"strings"

	"stockbizvault/database"
	"stockbizvault/handlers"

)

func main() {

        // =========================
        // DATABASE CONNECTION
        // =========================

        if err := database.Connect(); err != nil {
                panic(err)
        }

        
	// =========================
	// HOME ROUTE
	// =========================

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to StockBizVault!"))
	})

	// =========================
	// PRODUCT ROUTES
	// =========================

	// GET  /api/products
	// POST /api/products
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

	// Product-specific routes.
	http.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {

		// Search products.
		if strings.HasPrefix(r.URL.Path, "/api/products/search") {
			if r.Method == http.MethodGet {
				handlers.SearchProducts(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// Low-stock products.
		if r.URL.Path == "/api/products/low-stock" {
			if r.Method == http.MethodGet {
				handlers.GetLowStockProducts(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// Stock-in.
		if strings.HasSuffix(r.URL.Path, "/stock-in") {
			if r.Method == http.MethodPost {
				handlers.StockIn(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// Stock-out.
		if strings.HasSuffix(r.URL.Path, "/stock-out") {
			if r.Method == http.MethodPost {
				handlers.StockOut(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// Stock movements.
		if strings.HasSuffix(r.URL.Path, "/stock-movements") {
			if r.Method == http.MethodGet {
				handlers.GetStockMovements(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// Normal product operations.
		switch r.Method {
		case http.MethodGet:
			handlers.GetProduct(w, r)

		case http.MethodPut:
			handlers.UpdateProduct(w, r)

		case http.MethodDelete:
			handlers.DeleteProduct(w, r)

		default:
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
		}
	})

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
	// SALE TRANSACTION ROUTES
	// =========================

	// POST /api/sale-transactions
	http.HandleFunc("/api/sale-transactions", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodPost {
			handlers.CreateSaleTransaction(w, r)
			return
		}

		if r.Method == http.MethodGet {
			handlers.GetSaleTransactions(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})

	// =========================
	// SINGLE SALE TRANSACTION ROUTE
	// =========================

	// GET /api/sale-transactions/:id
	http.HandleFunc("/api/sale-transactions/", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetSaleTransaction(w, r)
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
	// CUSTOMER ROUTES
	// =========================

	// GET  /api/customers
	// POST /api/customers
	http.HandleFunc("/api/customers", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetCustomers(w, r)
			return
		}

		if r.Method == http.MethodPost {
			handlers.AddCustomer(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})

	// Customer-specific routes.
	//
	// GET    /api/customers/{id}
	// PUT    /api/customers/{id}
	// DELETE /api/customers/{id}
	// GET    /api/customers/{id}/debts
	// GET    /api/customers/{id}/payments
	http.HandleFunc("/api/customers/", func(w http.ResponseWriter, r *http.Request) {

		// =========================
		// CUSTOMER DEBT SUMMARY
		// =========================

		if strings.HasSuffix(r.URL.Path, "/debt-summary") {

			if r.Method == http.MethodGet {
				handlers.GetCustomerDebtSummary(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}
		// =========================
		// CUSTOMER DEBT ROUTES
		// =========================

		if strings.HasSuffix(r.URL.Path, "/debts") {

			if r.Method == http.MethodGet {
				handlers.GetCustomerDebts(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// =========================
		// CUSTOMER PAYMENT ROUTES
		// =========================

		if strings.HasSuffix(r.URL.Path, "/payments") {

			if r.Method == http.MethodGet {
				handlers.GetCustomerPayments(w, r)
				return
			}

			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
			return
		}

		// =========================
		// NORMAL CUSTOMER ROUTES
		// =========================

		switch r.Method {

		case http.MethodGet:
			handlers.GetCustomer(w, r)

		case http.MethodPut:
			handlers.UpdateCustomer(w, r)

		case http.MethodDelete:
			handlers.DeleteCustomer(w, r)

		default:
			http.Error(
				w,
				"Method not allowed",
				http.StatusMethodNotAllowed,
			)
		}
	})

	// =========================
	// CREDIT SALE ROUTES
	// =========================

	// POST /api/credit-sales
	http.HandleFunc("/api/credit-sales", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodPost {
			handlers.CreateCreditSale(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})
	// =========================
	// DEBT ROUTES
	// =========================

	// GET  /api/debts
	// POST /api/debts
	http.HandleFunc("/api/debts", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetDebts(w, r)
			return
		}

		if r.Method == http.MethodPost {
			handlers.CreateDebt(w, r)
			return
		}

		http.Error(
			w,
			"Method not allowed",
			http.StatusMethodNotAllowed,
		)
	})

	// =========================
	// PAYMENT ROUTES
	// =========================

	// GET  /api/payments
	// POST /api/payments
	http.HandleFunc("/api/payments", func(w http.ResponseWriter, r *http.Request) {

		if r.Method == http.MethodGet {
			handlers.GetPayments(w, r)
			return
		}

		if r.Method == http.MethodPost {
			handlers.CreatePayment(w, r)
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

	println("StockBizVault backend running on http://localhost:8080")

	http.ListenAndServe(":8080", corsMiddleware(http.DefaultServeMux))
}


func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        origin := r.Header.Get("Origin")

        allowedOrigins := map[string]bool{
            "http://localhost:5500":   true,
            "http://127.0.0.1:5500":   true,
        }

        if allowedOrigins[origin] {
            w.Header().Set("Access-Control-Allow-Origin", origin)
        }

        w.Header().Set("Vary", "Origin")
        w.Header().Set(
            "Access-Control-Allow-Methods",
            "GET, POST, PUT, DELETE, OPTIONS",
        )
        w.Header().Set(
            "Access-Control-Allow-Headers",
            "Content-Type, Authorization",
        )

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }

        next.ServeHTTP(w, r)
    })
}

