package main

import (
	"fmt"
	"net/http"

	"stockbizvault/handlers"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to StockBizVault!")
}

func main() {

	http.HandleFunc("/", homeHandler)

	http.HandleFunc("/api/products", handlers.GetProducts)

	fmt.Println("StockBizVault backend running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Server error:", err)
	}

}