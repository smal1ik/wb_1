package database

import (
	"errors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
)

var DB *gorm.DB

func Init() {
	dsn := "host=localhost user=postgres password=356211 dbname=wb port=5432 sslmode=disable"
	var err error

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database: ", err)
	}

	if err := DB.AutoMigrate(&Order{}); err != nil {
		log.Fatal("Migration failed: ", err)
	}
}

func InsertOrder(orderId string, rawData []byte) error {
	tx := DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	order := Order{
		OrderId: orderId,
		Data:    rawData,
	}
	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

func GetOrder(orderId string) ([]byte, error) {
	var order Order
	result := DB.First(&order, "order_id = ?", orderId)
	return order.Data, result.Error
}

func GetLastOrders(n int) ([]Order, error) {
	var orders []Order
	result := DB.Order("id DESC").Limit(n).Find(&orders)
	return orders, result.Error
}

func Exists(orderId string) bool {
	var order Order
	result := DB.First(&order, "order_id = ?", orderId)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return false
	}
	return true
}
