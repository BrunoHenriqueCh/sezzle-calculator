package main

import (
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"sezzle-calculator/backend/calculator"
)

// calculateRequest represents the expected JSON request body.
// Pointers distinguish missing or null operands from valid zero values.
type calculateRequest struct {
	Operation string   `json:"operation"`
	A         *float64 `json:"a"`
	B         *float64 `json:"b"`
}

// CalculateResponse represents a successful calculation.
type CalculateResponse struct {
	Result float64 `json:"result"`
}

// ErrorResponse provides a consistent JSON error format.
type ErrorResponse struct {
	Error string `json:"error"`
}

// calculateHandler validates the request, delegates the calculation
// to the calculator package and returns a JSON response.
func calculateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request calculateRequest
	var result float64

	// Decode the JSON request body into a Go struct.
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&request)

	if err != nil {
		writeError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Reject additional JSON values or unexpected trailing content.
	if decoder.Decode(&struct{}{}) != io.EOF {
		writeError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Both operands must be present before dereferencing the pointers.
	if request.A == nil || request.B == nil {
		writeError(w, "Both operands are required", http.StatusBadRequest)
		return
	}

	// Delegate arithmetic operations to the calculator package.
	switch request.Operation {
	case "add":
		result = calculator.Add(*request.A, *request.B)

	case "subtract":
		result = calculator.Subtract(*request.A, *request.B)

	case "multiply":
		result = calculator.Multiply(*request.A, *request.B)

	case "divide":
		result, err = calculator.Divide(*request.A, *request.B)

		if err != nil {
			writeError(w, err.Error(), http.StatusBadRequest)
			return
		}

	default:
		writeError(w, "Invalid operation", http.StatusBadRequest)
		return
	}

	// Reject infinite or NaN results because JSON cannot represent them.
	if math.IsInf(result, 0) || math.IsNaN(result) {
		writeError(w, "Invalid calculation result", http.StatusBadRequest)
		return
	}

	response := CalculateResponse{
		Result: result,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Failed to encode response:", err)
	}
}

// writeError sends a consistent JSON error response with an HTTP status code.
func writeError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := ErrorResponse{
		Error: message,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Println("Failed to encode response:", err)
	}
}
