package main

import (
	"fmt"
	"net/http"

	"unit-convertor/backend/api"
)

// main starts the unit conversion backend server on port 8080.
func main() {

	http.HandleFunc("/convert", api.ConvertHandler)

	fmt.Println("Server running on :8080")

	http.ListenAndServe(":8080", nil)
}
