package main

import "testing"

func TestAnalyzePropertyCheap(t *testing.T) {

	result := AnalyzeProperty(4000000, 50)

	if result.Category != "cheap" {
		t.Errorf(
			"Expected cheap, got %s",
			result.Category,
		)
	}
}

func TestAnalyzePropertyMedium(t *testing.T) {

	result := AnalyzeProperty(9000000, 50)

	if result.Category != "medium" {
		t.Errorf(
			"Expected medium, got %s",
			result.Category,
		)
	}
}

func TestAnalyzePropertyExpensive(t *testing.T) {

	result := AnalyzeProperty(20000000, 50)

	if result.Category != "expensive" {
		t.Errorf(
			"Expected expensive, got %s",
			result.Category,
		)
	}
}

func TestPricePerM2(t *testing.T) {

	result := AnalyzeProperty(10000000, 50)

	expected := 200000.0

	if result.PricePerM2 != expected {

		t.Errorf(
			"Expected %.2f, got %.2f",
			expected,
			result.PricePerM2,
		)
	}
}
