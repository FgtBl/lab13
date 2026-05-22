package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/nats-io/nats.go"
)

// =========================
// Входные данные
// =========================

type Property struct {
	RequestID string  `json:"request_id"`
	City      string  `json:"city"`
	District  string  `json:"district"`
	Price     float64 `json:"price"`
	Area      float64 `json:"area"`
}

// =========================
// Результат анализа
// =========================

type AnalysisResult struct {
	RequestID  string  `json:"request_id"`
	PricePerM2 float64 `json:"price_per_m2"`
	Category   string  `json:"category"`
	Worker     string  `json:"worker"`
}

// =========================
// Метрика
// =========================

var processedTasks int

// =========================
// Основная функция
// =========================

func main() {

	// =====================
	// Имя воркера
	// =====================

	workerName := os.Getenv("WORKER_NAME")

	if workerName == "" {
		workerName = "worker-unknown"
	}

	// =====================
	// Логирование
	// =====================

	logFile, err := os.OpenFile(
		"agent.log",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0666,
	)

	if err != nil {
		log.Fatal(err)
	}

	defer logFile.Close()

	// Логи в файл и консоль
	multiWriter := io.MultiWriter(
		os.Stdout,
		logFile,
	)

	log.SetOutput(multiWriter)

	// =====================
	// Подключение к NATS
	// =====================

	nc, err := nats.Connect(
		"nats://127.0.0.1:4222",
	)

	if err != nil {

		log.Println(
			"ERROR: NATS connection failed:",
			err,
		)

		return
	}

	defer nc.Close()

	log.Printf(
		"INFO: %s started",
		workerName,
	)

	// =====================
	// Подписка Queue Group
	// =====================

	_, err = nc.QueueSubscribe(
		"realestate.price.request",
		"price-workers",

		func(msg *nats.Msg) {

			log.Println(
				"INFO: New task received",
			)

			var property Property

			// =================
			// JSON parsing
			// =================

			err := json.Unmarshal(
				msg.Data,
				&property,
			)

			if err != nil {

				log.Println(
					"ERROR: JSON parse error:",
					err,
				)

				return
			}

			// =================
			// Проверка данных
			// =================

			if property.Area <= 0 {

				log.Println(
					"ERROR: Invalid area",
				)

				return
			}

			// =================
			// Анализ
			// =================

			result := AnalyzeProperty(
				property.Price,
				property.Area,
			)

			// =================
			// Формирование ответа
			// =================

			response := AnalysisResult{
				RequestID:  property.RequestID,
				PricePerM2: result.PricePerM2,
				Category:   result.Category,
				Worker:     workerName,
			}

			resultJSON, err := json.Marshal(
				response,
			)

			if err != nil {

				log.Println(
					"ERROR: JSON marshal error:",
					err,
				)

				return
			}

			// =================
			// Отправка ответа
			// =================

			err = nc.Publish(
				"realestate.price.response",
				resultJSON,
			)

			if err != nil {

				log.Println(
					"ERROR: Publish failed:",
					err,
				)

				return
			}

			// =================
			// Метрика
			// =================

			processedTasks++

			log.Printf(
				"INFO: %s processed task ID=%s",
				workerName,
				property.RequestID,
			)

			log.Printf(
				"INFO: Processed tasks total=%d",
				processedTasks,
			)

			fmt.Printf(
				"%s processed property %s\n",
				workerName,
				property.RequestID,
			)
		},
	)

	if err != nil {
		log.Fatal(err)
	}

	// =====================
	// Бесконечное ожидание
	// =====================

	select {}
}
