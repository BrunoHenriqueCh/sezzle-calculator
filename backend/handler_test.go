package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculateAdd(t *testing.T) {
	body := `{"operation":"add","a":4,"b":6}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var response CalculateResponse

	err := json.Unmarshal(recorder.Body.Bytes(), &response)

	if err != nil {
		t.Fatal(err)
	}

	if response.Result != 10 {
		t.Errorf("expected 10, got %v", response.Result)
	}
}

func TestCalculateSubtract(t *testing.T) {
	body := `{"operation":"subtract","a":10,"b":2}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var response CalculateResponse

	err := json.Unmarshal(recorder.Body.Bytes(), &response)

	if err != nil {
		t.Fatal(err)
	}

	if response.Result != 8 {
		t.Errorf("expected 8, got %v", response.Result)
	}
}

func TestCalculateMultiply(t *testing.T) {
	body := `{"operation":"multiply","a":10,"b":2}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var response CalculateResponse

	err := json.Unmarshal(recorder.Body.Bytes(), &response)

	if err != nil {
		t.Fatal(err)
	}

	if response.Result != 20 {
		t.Errorf("expected 20, got %v", response.Result)
	}
}

func TestCalculateDivide(t *testing.T) {
	body := `{"operation":"divide","a":10,"b":2}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	var response CalculateResponse

	err := json.Unmarshal(recorder.Body.Bytes(), &response)

	if err != nil {
		t.Fatal(err)
	}

	if response.Result != 5 {
		t.Errorf("expected 5, got %v", response.Result)
	}
}

func TestCalculateDivideByZero(t *testing.T) {
	body := `{"operation":"divide","a":10,"b":0}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestCalculateInvalidOperation(t *testing.T) {
	body := `{"operation":"testing","a":10,"b":2}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestCalculateMissingOperand(t *testing.T) {
	body := `{"operation":"add","b":2}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}

func TestCalculateInvalidJSON(t *testing.T) {
	body := `{"operation":"add","a":,"b":2}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}

	var response ErrorResponse

	err := json.Unmarshal(recorder.Body.Bytes(), &response)

	if err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	if response.Error != "Invalid request" {
		t.Errorf("expected Invalid request, got %v", response.Error)
	}
}

func TestCalculateInvalidMethod(t *testing.T) {
	request := httptest.NewRequest(
		http.MethodGet,
		"/api/calculate",
		nil,
	)

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d",
			http.StatusMethodNotAllowed, recorder.Code)
	}
}

func TestCalculateOverflow(t *testing.T) {
	body := `{"operation":"multiply","a":1e308,"b":10}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/calculate",
		strings.NewReader(body),
	)

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	calculateHandler(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d",
			http.StatusBadRequest, recorder.Code)
	}
}
