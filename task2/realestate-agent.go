package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/nats-io/nats.go"
)

type Property struct {
	RequestID string  `json:"request_id"`
	City      string  `json:"city"`
	District  string  `json:"district"`
	Price     float64 `json:"price"`
	Area      float64 `json:"area"`
}

type AnalysisResult struct {
	RequestID  string  `json:"request_id"`
	PricePerM2 float64 `json:"price_per_m2"`
	Category   string  `json:"category"`
	Worker     string  `json:"worker"`
}

func main() {

	workerName := os.Getenv("WORKER_NAME")

	if workerName == "" {
		workerName = "worker-unknown"
	}

	nc, err := nats.Connect(nats.DefaultURL)

	if err != nil {
		log.Fatal(err)
	}

	defer nc.Close()

	log.Printf("INFO: %s started", workerName)

	_, err = nc.QueueSubscribe(
		"realestate.price.request",
		"price-workers",
		func(msg *nats.Msg) {

			var property Property

			err := json.Unmarshal(msg.Data, &property)

			if err != nil {
				log.Println(err)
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
				RequestID:  property.RequestID,
				PricePerM2: pricePerM2,
				Category:   category,
				Worker:     workerName,
			}

			data, _ := json.Marshal(result)

			nc.Publish(
				"realestate.price.response",
				data,
			)

			log.Printf(
				"INFO: %s processed task ID=%d",
				workerName,
				property.RequestID,
			)

			fmt.Printf(
				"%s processed property %d\n",
				workerName,
				property.RequestID,
			)
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	select {}
}
