package main

import (
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"sezzle-calculator/backend/calculator"
)

type calculateRequest struct {
	Operation string   `json:"operation"`
	A         *float64 `json:"a"`
	B         *float64 `json:"b"`
}

type CalculateResponse struct {
	Result float64 `json:"result"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func calculateHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request calculateRequest
	var result float64

	//handling to ensure the decoder does not ignore additional information
	//  sent after the first JSON object
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&request)

	if err != nil {
		writeError(w, "Invalid request", http.StatusBadRequest)
	}

	//check whether we have reached the end of the request content
	// after reading the first JSON object
	if decoder.Decode(&struct{}{}) != io.EOF {
		writeError(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if request.A == nil || request.B == nil {
		writeError(w, "Both operands are required", http.StatusBadRequest)
		return
	}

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

	//checks if the result is infinite, negative or positive or if it's not a number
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
