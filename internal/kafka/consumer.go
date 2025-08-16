package kafka

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
	"wb_1/internal/cache"
	db "wb_1/internal/database"
)

func RunConsumer() {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "orders",
		GroupID: "order-consumer",
	})

	defer reader.Close()

	log.Println("Consumer started")

	for {
		msg, err := reader.FetchMessage(context.Background())
		if err != nil {
			log.Println("Read from kafka failed: ", err)
			continue
		}

		var order map[string]interface{}
		if err := json.Unmarshal(msg.Value, &order); err != nil {
			log.Println("JSON unmarshal error: ", err)
			acceptMessage(reader, msg)
			continue
		}

		if db.Exists(order["order_uid"].(string)) {
			log.Println("Order already exists: ", order["order_uid"])
			acceptMessage(reader, msg)
			continue
		}

		if err := db.InsertOrder(order["order_uid"].(string), msg.Value); err != nil {
			log.Println("Insert order failed: ", err)
			continue
		}

		cache.Set(order["order_uid"].(string), msg.Value)
		acceptMessage(reader, msg)
	}
}

func acceptMessage(reader *kafka.Reader, msg kafka.Message) {
	if err := reader.CommitMessages(context.Background(), msg); err != nil {
		log.Println("Commit messages failed: ", err)
	}
}
