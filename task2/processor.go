package main

func AnalyzeProperty(price float64, area float64) AnalysisResult {

	pricePerM2 := price / area

	category := "medium"

	if pricePerM2 < 100000 {
		category = "cheap"
	} else if pricePerM2 > 250000 {
		category = "expensive"
	}

	return AnalysisResult{
		PricePerM2: pricePerM2,
		Category:   category,
	}
}
