package calculator

import (
	"testing"
)

// Unit tests for arithmetic operations, including edge cases
// such as negative numbers, decimal results and division by zero.
func TestAdd(t *testing.T) {

	//Arrange - Expected Value
	expected := 10.0

	//Act - Execute the operation
	result := Add(4, 6)

	//Assert - Verify the result
	if result != float64(expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestSubtract(t *testing.T) {
	result := Subtract(4, 6)
	expected := -2

	if result != float64(expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestMultiply(t *testing.T) {
	result := Multiply(4, 6)
	expected := 24

	if result != float64(expected) {
		t.Errorf("expected %v, got %v", expected, result)
	}

}

func TestDivide(t *testing.T) {
	result, err := Divide(10, 2)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != 5 {
		t.Errorf("Expected 5, got %v", result)
	}
}

func TestDivideByZero(t *testing.T) {
	_, err := Divide(10, 0)

	if err == nil {
		t.Error("Expected an error when divided by zero")
	}
}

func TestMultiplyByZero(t *testing.T) {
	expected := 0
	result := Multiply(5, 0)

	if result != float64(expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestDivideDecimals(t *testing.T) {
	expected := 2.5
	result, err := Divide(5, 2)

	if err != nil {
		t.Fatal(err)
	}

	if result != float64(expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestAddNegativeNumbers(t *testing.T) {
	expected := -10
	result := Add(-4, -6)

	if result != float64(expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}
