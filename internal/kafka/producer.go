package kafka

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
	"os"
)

func RunProducer() {
	data, err := os.ReadFile("internal/data/models.json")
	if err != nil {
		log.Fatal(err)
	}

	var orders []interface{}
	if err := json.Unmarshal(data, &orders); err != nil {
		log.Fatal(err)
	}

	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "orders",
	})
	defer writer.Close()

	for _, order := range orders {
		orderBytes, err := json.Marshal(order)
		if err != nil {
			log.Fatal(err)
			continue
		}

		err = writer.WriteMessages(
			context.Background(),
			kafka.Message{
				Value: orderBytes,
			},
		)
		if err != nil {
			log.Fatal(err)
		}
	}

	log.Println("Messages sent!")
}
