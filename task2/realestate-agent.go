package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/nats-io/nats.go"
)

type Property struct {
	ID       int     `json:"id"`
	City     string  `json:"city"`
	District string  `json:"district"`
	Price    float64 `json:"price"`
	Area     float64 `json:"area"`
}

type AnalysisResult struct {
	ID         int     `json:"id"`
	PricePerM2 float64 `json:"price_per_m2"`
	Category   string  `json:"category"`
}

// Счётчик обработанных задач
var processedTasks int

func main() {

	// Создание файла логов
	logFile, err := os.OpenFile(
		"agent.log",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0666,
	)

	if err != nil {
		log.Fatal(err)
	}

	defer logFile.Close()

	// Вывод логов в консоль и файл
	log.SetOutput(logFile)

	// Подключение к NATS
	nc, err := nats.Connect(nats.DefaultURL)

	if err != nil {
		log.Println("ERROR: NATS connection failed:", err)
		return
	}

	defer nc.Close()

	log.Println("INFO: Price Analysis Agent started")

	_, err = nc.Subscribe("realestate.price.request", func(msg *nats.Msg) {

		log.Println("INFO: New task received")

		var property Property

		err := json.Unmarshal(msg.Data, &property)

		if err != nil {
			log.Println("ERROR: JSON parse error:", err)
			return
		}

		if property.Area <= 0 {
			log.Println("ERROR: Invalid area")
			return
		}

		pricePerM2 := property.Price / property.Area

		category := "medium"

		if pricePerM2 < 100000 {
			category = "cheap"
		} else if pricePerM2 > 250000 {
			category = "expensive"
		}

		result := AnalysisResult{
			ID:         property.ID,
			PricePerM2: pricePerM2,
			Category:   category,
		}

		resultJSON, err := json.Marshal(result)

		if err != nil {
			log.Println("ERROR: JSON marshal error:", err)
			return
		}

		err = nc.Publish(
			"realestate.price.response",
			resultJSON,
		)

		if err != nil {
			log.Println("ERROR: Publish failed:", err)
			return
		}

		// Увеличение счётчика
		processedTasks++

		log.Printf(
			"INFO: Property ID=%d processed successfully",
			property.ID,
		)

		log.Printf(
			"INFO: Processed tasks total=%d",
			processedTasks,
		)

		fmt.Println("Processed:", property.ID)
	})

	if err != nil {
		log.Fatal(err)
	}

	select {}
}
