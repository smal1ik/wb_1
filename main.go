package main

import (
	"wb_1/internal/api"
	"wb_1/internal/cache"
	"wb_1/internal/database"
	"wb_1/internal/kafka"
)

func main() {
	// Инициализация БД и миграция
	database.Init()

	// Инициализация кэша
	cache.InitCache(50)

	// Запуск консьюмера
	go kafka.RunConsumer()

	// Запуска API сервера
	go api.StartServer()

	// Отправка тестовых сообщений
	kafka.RunProducer()

	select {}
}
