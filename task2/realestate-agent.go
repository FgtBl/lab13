package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
)

// Входные данные
type Property struct {
	ID       int     `json:"id"`
	City     string  `json:"city"`
	District string  `json:"district"`
	Price    float64 `json:"price"`
	Area     float64 `json:"area"`
}

// Результат анализа
type AnalysisResult struct {
	ID         int     `json:"id"`
	PricePerM2 float64 `json:"price_per_m2"`
	Category   string  `json:"category"`
}

func main() {

	// Подключение к NATS
	nc, err := nats.Connect("nats://localhost:4222")

	if err != nil {
		log.Fatal(err)
	}

	defer nc.Close()

	fmt.Println("Price Analysis Agent started...")

	// Подписка на очередь
	_, err = nc.Subscribe("realestate.price.request", func(msg *nats.Msg) {

		var property Property

		// Чтение JSON
		err := json.Unmarshal(msg.Data, &property)

		if err != nil {
			log.Println("JSON parse error:", err)
			return
		}

		// Проверка площади
		if property.Area <= 0 {
			log.Println("Invalid area")
			return
		}

		// Расчёт цены за квадратный метр
		pricePerM2 := property.Price / property.Area

		// Категория недвижимости
		category := "medium"

		if pricePerM2 < 100000 {
			category = "cheap"
		} else if pricePerM2 > 250000 {
			category = "expensive"
		}

		// Формирование результата
		result := AnalysisResult{
			ID:         property.ID,
			PricePerM2: pricePerM2,
			Category:   category,
		}

		// Преобразование в JSON
		resultJSON, err := json.Marshal(result)

		if err != nil {
			log.Println("JSON marshal error:", err)
			return
		}

		// Публикация результата
		err = nc.Publish("realestate.price.response", resultJSON)

		if err != nil {
			log.Println("Publish error:", err)
			return
		}

		fmt.Println("Processed property ID:", property.ID)
	})

	if err != nil {
		log.Fatal(err)
	}

	// Ожидание сообщений
	select {}
}
